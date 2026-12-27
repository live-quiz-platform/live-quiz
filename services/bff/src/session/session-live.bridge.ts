import { IncomingMessage } from 'http';
import { Socket } from 'net';
import {
  Injectable,
  Logger,
  OnApplicationBootstrap,
  OnModuleDestroy,
} from '@nestjs/common';
import { HttpAdapterHost } from '@nestjs/core';
import { WebSocket, WebSocketServer } from 'ws';
import { AccessTokenVerifier } from '../users/access-token.verifier';
import { SessionService } from './session.service';
import { SessionWatch } from './session.client';

const LIVE_PATH = /^\/api\/sessions\/([^/]+)\/live\/?$/;

@Injectable()
export class SessionLiveBridge
  implements OnApplicationBootstrap, OnModuleDestroy
{
  private readonly logger = new Logger(SessionLiveBridge.name);
  private websocketServer?: WebSocketServer;
  private httpServer?: {
    on: (
      event: 'upgrade',
      listener: (
        request: IncomingMessage,
        socket: Socket,
        head: Buffer,
      ) => void,
    ) => void;
    off: (
      event: 'upgrade',
      listener: (
        request: IncomingMessage,
        socket: Socket,
        head: Buffer,
      ) => void,
    ) => void;
  };
  private readonly sockets = new Set<WebSocket>();
  private readonly watches = new Set<SessionWatch>();

  constructor(
    private readonly adapterHost: HttpAdapterHost,
    private readonly accessTokenVerifier: AccessTokenVerifier,
    private readonly sessionService: SessionService,
  ) {}

  onApplicationBootstrap() {
    this.httpServer = this.adapterHost.httpAdapter.getHttpServer();
    this.websocketServer = new WebSocketServer({ noServer: true });
    this.httpServer?.on('upgrade', this.handleUpgrade);
  }

  onModuleDestroy() {
    this.httpServer?.off('upgrade', this.handleUpgrade);
    for (const watch of this.watches) {
      watch.cancel();
    }
    this.watches.clear();
    for (const socket of this.sockets) {
      socket.close();
    }
    this.sockets.clear();
    this.websocketServer?.close();
  }

  private readonly handleUpgrade = (
    request: IncomingMessage,
    socket: Socket,
    head: Buffer,
  ) => {
    const url = new URL(request.url ?? '', 'http://localhost');
    const match = LIVE_PATH.exec(url.pathname);
    if (!match) {
      return;
    }

    let identity;
    try {
      identity = this.accessTokenVerifier.verifyAccessToken(
        this.readToken(request, url),
      );
    } catch {
      socket.write('HTTP/1.1 401 Unauthorized\r\nConnection: close\r\n\r\n');
      socket.destroy();
      return;
    }

    this.websocketServer?.handleUpgrade(request, socket, head, (websocket) => {
      this.attach(websocket, identity, decodeURIComponent(match[1]));
    });
  };

  private attach(
    websocket: WebSocket,
    identity: { userId: string; role: string },
    sessionId: string,
  ) {
    this.sockets.add(websocket);
    let watch: SessionWatch | undefined;

    try {
      watch = this.sessionService.watchSession(identity, sessionId, {
        onEvent: (event) => {
          if (websocket.readyState === WebSocket.OPEN) {
            websocket.send(JSON.stringify(event));
          }
        },
        onError: (error) => {
          this.logger.warn(
            `WatchSession failed for ${sessionId}: ${String(error)}`,
          );
          websocket.close();
        },
        onEnd: () => {
          websocket.close();
        },
      });
      this.watches.add(watch);
    } catch (error) {
      this.logger.warn(
        `WatchSession could not start for ${sessionId}: ${String(error)}`,
      );
      websocket.close();
      return;
    }

    websocket.on('close', () => {
      this.sockets.delete(websocket);
      if (watch) {
        this.watches.delete(watch);
        watch.cancel();
      }
    });
  }

  private readToken(request: IncomingMessage, url: URL): string {
    const queryToken = url.searchParams.get('token')?.trim();
    if (queryToken) {
      return queryToken;
    }

    const authorization = request.headers.authorization;
    if (!authorization) {
      throw new Error('missing access token');
    }

    const [scheme, token, ...rest] = authorization.trim().split(/\s+/);
    if (scheme?.toLowerCase() !== 'bearer' || !token || rest.length > 0) {
      throw new Error('invalid authorization header');
    }

    return token;
  }
}
