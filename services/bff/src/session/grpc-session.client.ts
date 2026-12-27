import { existsSync, readFileSync } from 'fs';
import { join, resolve } from 'path';
import { Injectable, Logger, OnModuleDestroy } from '@nestjs/common';
import { ConfigService } from '@nestjs/config';
import * as grpc from '@grpc/grpc-js';
import * as protoLoader from '@grpc/proto-loader';
import {
  CallerIdentity,
  CreatedSession,
  JoinedSession,
  LiveQuestion,
  ScheduleSessionInput,
  ScheduledSessionCreated,
  ScheduledSessionList,
  ScheduledSessionSummary,
  SessionClient,
  SessionCommandResult,
  SessionDetails,
  SessionEvent,
  SessionParticipant,
  SessionWatch,
  SessionWatchHandlers,
  SubmitAnswerResult,
} from './session.client';
import { mapSessionGrpcError } from './session-grpc-error.mapper';

type GrpcUnary<TReq, TRes> = (
  request: TReq,
  metadata: grpc.Metadata,
  callback: (error: grpc.ServiceError | null, response: TRes) => void,
) => void;

type ProtoTimestamp = {
  seconds?: string | number;
  nanos?: number;
};

type ProtoParticipant = {
  userId?: string;
  displayName?: string;
};

type ProtoOption = {
  id?: string;
  text?: string;
};

type ProtoQuestion = {
  position?: number;
  text?: string;
  type?: string;
  options?: ProtoOption[];
  deadlineAt?: ProtoTimestamp | string;
};

type ProtoScheduledSession = {
  sessionId?: string;
  quizId?: string;
  courseId?: string;
  title?: string;
  scheduledAt?: ProtoTimestamp | string;
};

type ProtoSessionEvent = {
  sessionId?: string;
  type?: string;
  state?: string;
  joinCode?: string;
  participants?: ProtoParticipant[];
  question?: ProtoQuestion;
};

type SessionServiceClient = {
  createSession: GrpcUnary<
    { quizId: string },
    { sessionId?: string; joinCode?: string; state?: string }
  >;
  getSession: GrpcUnary<
    { sessionId: string },
    {
      sessionId?: string;
      joinCode?: string;
      state?: string;
      participants?: ProtoParticipant[];
      question?: ProtoQuestion;
    }
  >;
  joinSession: GrpcUnary<
    { code: string },
    { sessionId?: string; state?: string }
  >;
  startSession: GrpcUnary<
    { sessionId: string },
    { sessionId?: string; state?: string; currentQuestionPosition?: number }
  >;
  closeQuestion: GrpcUnary<
    { sessionId: string },
    { sessionId?: string; state?: string }
  >;
  submitAnswer: GrpcUnary<
    { sessionId: string; optionIds: string[] },
    { accepted?: boolean }
  >;
  nextQuestion: GrpcUnary<
    { sessionId: string },
    { sessionId?: string; state?: string; currentQuestionPosition?: number }
  >;
  finishSession: GrpcUnary<
    { sessionId: string },
    { sessionId?: string; state?: string }
  >;
  scheduleSession: GrpcUnary<
    {
      quizId: string;
      scheduledAt: { seconds: number; nanos: number };
      courseId: string;
    },
    { sessionId?: string; state?: string }
  >;
  openLobby: GrpcUnary<
    { sessionId: string },
    { sessionId?: string; joinCode?: string; state?: string }
  >;
  listScheduledSessions: GrpcUnary<
    { courseId?: string },
    { sessions?: ProtoScheduledSession[] }
  >;
  watchSession: (
    request: { sessionId: string },
    metadata: grpc.Metadata,
  ) => grpc.ClientReadableStream<ProtoSessionEvent>;
  close: () => void;
};

@Injectable()
export class GrpcSessionClient implements SessionClient, OnModuleDestroy {
  private readonly logger = new Logger(GrpcSessionClient.name);
  private client?: SessionServiceClient;

  constructor(private readonly config: ConfigService) {}

  onModuleDestroy() {
    this.client?.close();
  }

  createSession(
    identity: CallerIdentity,
    quizId: string,
  ): Promise<CreatedSession> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.createSession, identity, { quizId }),
    ).then((response) => ({
      sessionId: response.sessionId ?? '',
      joinCode: response.joinCode ?? '',
      state: this.toState(response.state),
    }));
  }

  getSession(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<SessionDetails> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.getSession, identity, { sessionId }),
    ).then((response) => ({
      sessionId: response.sessionId ?? sessionId,
      joinCode: response.joinCode ?? '',
      state: this.toState(response.state),
      participants: this.toParticipants(response.participants),
      question: this.toQuestion(response.question),
    }));
  }

  joinSession(identity: CallerIdentity, code: string): Promise<JoinedSession> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.joinSession, identity, { code }),
    ).then((response) => ({
      sessionId: response.sessionId ?? '',
      state: this.toState(response.state),
    }));
  }

  startSession(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<SessionCommandResult> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.startSession, identity, { sessionId }),
    ).then((response) => this.toCommandResult(response, sessionId));
  }

  closeQuestion(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<SessionCommandResult> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.closeQuestion, identity, { sessionId }),
    ).then((response) => this.toCommandResult(response, sessionId));
  }

  submitAnswer(
    identity: CallerIdentity,
    sessionId: string,
    optionIds: string[],
  ): Promise<SubmitAnswerResult> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.submitAnswer, identity, {
        sessionId,
        optionIds,
      }),
    ).then((response) => ({
      accepted: Boolean(response.accepted),
    }));
  }

  nextQuestion(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<SessionCommandResult> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.nextQuestion, identity, { sessionId }),
    ).then((response) => this.toCommandResult(response, sessionId));
  }

  finishSession(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<SessionCommandResult> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.finishSession, identity, { sessionId }),
    ).then((response) => this.toCommandResult(response, sessionId));
  }

  scheduleSession(
    identity: CallerIdentity,
    input: ScheduleSessionInput,
  ): Promise<ScheduledSessionCreated> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.scheduleSession, identity, {
        quizId: input.quizId,
        scheduledAt: this.toTimestamp(input.scheduledAt),
        courseId: input.courseId,
      }),
    ).then((response) => ({
      sessionId: response.sessionId ?? '',
      state: this.toState(response.state),
    }));
  }

  openLobby(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<CreatedSession> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.openLobby, identity, { sessionId }),
    ).then((response) => ({
      sessionId: response.sessionId ?? sessionId,
      joinCode: response.joinCode ?? '',
      state: this.toState(response.state),
    }));
  }

  listScheduledSessions(
    identity: CallerIdentity,
    courseId?: string,
  ): Promise<ScheduledSessionList> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.listScheduledSessions, identity, {
        courseId: courseId ?? '',
      }),
    ).then((response) => ({
      sessions: (response.sessions ?? []).map((session) =>
        this.toScheduledSession(session),
      ),
    }));
  }

  watchSession(
    identity: CallerIdentity,
    sessionId: string,
    handlers: SessionWatchHandlers,
  ): SessionWatch {
    const client = this.getClient();
    const metadata = this.metadata(identity);
    const stream = client.watchSession({ sessionId }, metadata);

    stream.on('data', (event: ProtoSessionEvent) => {
      handlers.onEvent(this.toEvent(event, sessionId));
    });
    stream.on('error', (error: unknown) => {
      handlers.onError(error);
    });
    stream.on('end', () => {
      handlers.onEnd();
    });

    return {
      cancel: () => {
        stream.cancel();
      },
    };
  }

  private async call<T>(action: () => Promise<T>): Promise<T> {
    try {
      return await action();
    } catch (error) {
      mapSessionGrpcError(error);
    }
  }

  private unary<TReq, TRes>(
    client: object,
    method: GrpcUnary<TReq, TRes>,
    identity: CallerIdentity,
    request: TReq,
  ): Promise<TRes> {
    const metadata = this.metadata(identity);

    return new Promise((resolvePromise, reject) => {
      method.call(client, request, metadata, (error, response) => {
        if (error) {
          reject(error);
          return;
        }
        resolvePromise(response);
      });
    });
  }

  private metadata(identity: CallerIdentity): grpc.Metadata {
    const metadata = new grpc.Metadata();
    metadata.set('x-user-id', identity.userId);
    metadata.set('x-user-role', identity.role);
    return metadata;
  }

  private getClient(): SessionServiceClient {
    this.ensureClient();
    return this.client!;
  }

  private ensureClient() {
    if (this.client) {
      return;
    }

    const url = this.config.getOrThrow<string>('SESSION_GRPC_URL');
    const protoPath = this.resolveProtoPath();
    const credentials = this.createCredentials();
    const serverName = this.config.get<string>(
      'SESSION_TLS_SERVER_NAME',
      'session',
    );

    const sessionPackage = grpc.loadPackageDefinition(
      protoLoader.loadSync(protoPath, {
        keepCase: false,
        longs: String,
        enums: String,
        defaults: true,
        oneofs: true,
      }),
    ) as unknown as {
      session: {
        v1: {
          SessionService: new (
            address: string,
            credentials: grpc.ChannelCredentials,
            options?: grpc.ChannelOptions,
          ) => SessionServiceClient;
        };
      };
    };

    this.client = new sessionPackage.session.v1.SessionService(
      url,
      credentials,
      {
        'grpc.ssl_target_name_override': serverName,
        'grpc.default_authority': serverName,
      },
    );
    this.logger.log(`Session gRPC client ready (${url})`);
  }

  private createCredentials(): grpc.ChannelCredentials {
    const caFile = this.config.get<string>('SESSION_TLS_CA_FILE');
    if (!caFile) {
      throw new Error('SESSION_TLS_CA_FILE is required for session gRPC TLS');
    }

    return grpc.credentials.createSsl(readFileSync(caFile));
  }

  private resolveProtoPath(): string {
    const configured = this.config.get<string>('SESSION_PROTO_PATH');
    const candidates = [
      configured ? resolve(process.cwd(), configured) : undefined,
      resolve(process.cwd(), 'proto/session/v1/session.proto'),
      resolve(process.cwd(), '../../proto/session/v1/session.proto'),
      join(__dirname, '../../../../proto/session/v1/session.proto'),
      join(__dirname, '../../../proto/session/v1/session.proto'),
    ].filter((value): value is string => Boolean(value));

    const protoPath = candidates.find((candidate) => existsSync(candidate));
    if (!protoPath) {
      throw new Error(
        `session proto not found; checked: ${candidates.join(', ')}`,
      );
    }

    return protoPath;
  }

  private toCommandResult(
    response: {
      sessionId?: string;
      state?: string;
      currentQuestionPosition?: number;
    },
    sessionId: string,
  ): SessionCommandResult {
    const result: SessionCommandResult = {
      sessionId: response.sessionId ?? sessionId,
      state: this.toState(response.state),
    };
    if (response.currentQuestionPosition) {
      result.currentQuestionPosition = Number(response.currentQuestionPosition);
    }
    return result;
  }

  private toEvent(event: ProtoSessionEvent, sessionId: string): SessionEvent {
    return {
      sessionId: event.sessionId ?? sessionId,
      type: this.toEventType(event.type),
      state: this.toState(event.state),
      joinCode: event.joinCode || undefined,
      participants: this.toParticipants(event.participants),
      question: this.toQuestion(event.question),
    };
  }

  private toParticipants(
    participants: ProtoParticipant[] | undefined,
  ): SessionParticipant[] {
    return (participants ?? []).map((participant) => ({
      userId: participant.userId ?? '',
      displayName: participant.displayName ?? '',
    }));
  }

  private toQuestion(
    question: ProtoQuestion | undefined,
  ): LiveQuestion | undefined {
    if (!question || (!question.text && !question.position)) {
      return undefined;
    }

    return {
      position: Number(question.position ?? 0),
      text: question.text ?? '',
      type: question.type ?? '',
      options: (question.options ?? []).map((option) => ({
        id: option.id ?? '',
        text: option.text ?? '',
      })),
      deadlineAt: this.toIso(question.deadlineAt),
    };
  }

  private toScheduledSession(
    session: ProtoScheduledSession,
  ): ScheduledSessionSummary {
    return {
      sessionId: session.sessionId ?? '',
      quizId: session.quizId ?? '',
      courseId: session.courseId ?? '',
      title: session.title ?? '',
      scheduledAt: this.toIso(session.scheduledAt) ?? '',
    };
  }

  private toTimestamp(value: string): { seconds: number; nanos: number } {
    const millis = Date.parse(value);
    return {
      seconds: Math.floor(millis / 1000),
      nanos: (millis % 1000) * 1e6,
    };
  }

  private toIso(value: ProtoTimestamp | string | undefined): string | undefined {
    if (!value) {
      return undefined;
    }
    if (typeof value === 'string') {
      return value;
    }

    const seconds = Number(value.seconds ?? 0);
    const nanos = Number(value.nanos ?? 0);
    if (!seconds && !nanos) {
      return undefined;
    }

    return new Date(seconds * 1000 + Math.floor(nanos / 1e6)).toISOString();
  }

  private toState(state: string | undefined): string {
    switch (state) {
      case 'SESSION_STATE_LOBBY':
        return 'lobby';
      case 'SESSION_STATE_QUESTION_OPEN':
        return 'question_open';
      case 'SESSION_STATE_QUESTION_CLOSED':
        return 'question_closed';
      case 'SESSION_STATE_FINISHED':
        return 'finished';
      case 'SESSION_STATE_SCHEDULED':
        return 'scheduled';
      default:
        return state ?? '';
    }
  }

  private toEventType(type: string | undefined): string {
    switch (type) {
      case 'SESSION_EVENT_TYPE_SNAPSHOT':
        return 'snapshot';
      case 'SESSION_EVENT_TYPE_STATE_CHANGED':
        return 'state_changed';
      case 'SESSION_EVENT_TYPE_PARTICIPANT_JOINED':
        return 'participant_joined';
      case 'SESSION_EVENT_TYPE_QUESTION_OPENED':
        return 'question_opened';
      case 'SESSION_EVENT_TYPE_QUESTION_CLOSED':
        return 'question_closed';
      case 'SESSION_EVENT_TYPE_SESSION_FINISHED':
        return 'session_finished';
      default:
        return type ?? '';
    }
  }
}
