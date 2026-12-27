import { ForbiddenException, Inject, Injectable } from '@nestjs/common';
import {
  CallerIdentity,
  SESSION_CLIENT,
  SessionClient,
} from './session.client';

@Injectable()
export class SessionService {
  constructor(
    @Inject(SESSION_CLIENT) private readonly sessionClient: SessionClient,
  ) {}

  createSession(identity: CallerIdentity, quizId: string) {
    this.requireProfessor(identity);
    return this.sessionClient.createSession(identity, quizId);
  }

  getSession(identity: CallerIdentity, sessionId: string) {
    this.requireProfessor(identity);
    return this.sessionClient.getSession(identity, sessionId);
  }

  joinSession(identity: CallerIdentity, code: string) {
    this.requireStudent(identity);
    return this.sessionClient.joinSession(identity, code);
  }

  startSession(identity: CallerIdentity, sessionId: string) {
    this.requireProfessor(identity);
    return this.sessionClient.startSession(identity, sessionId);
  }

  closeQuestion(identity: CallerIdentity, sessionId: string) {
    this.requireProfessor(identity);
    return this.sessionClient.closeQuestion(identity, sessionId);
  }

  submitAnswer(
    identity: CallerIdentity,
    sessionId: string,
    optionIds: string[],
  ) {
    this.requireStudent(identity);
    return this.sessionClient.submitAnswer(identity, sessionId, optionIds);
  }

  nextQuestion(identity: CallerIdentity, sessionId: string) {
    this.requireProfessor(identity);
    return this.sessionClient.nextQuestion(identity, sessionId);
  }

  finishSession(identity: CallerIdentity, sessionId: string) {
    this.requireProfessor(identity);
    return this.sessionClient.finishSession(identity, sessionId);
  }

  scheduleSession(
    identity: CallerIdentity,
    input: { quizId: string; scheduledAt: string; courseId: string },
  ) {
    this.requireProfessor(identity);
    return this.sessionClient.scheduleSession(identity, input);
  }

  openLobby(identity: CallerIdentity, sessionId: string) {
    this.requireProfessor(identity);
    return this.sessionClient.openLobby(identity, sessionId);
  }

  listScheduledSessions(identity: CallerIdentity, courseId?: string) {
    this.requireProfessor(identity);
    return this.sessionClient.listScheduledSessions(identity, courseId);
  }

  watchSession(
    identity: CallerIdentity,
    sessionId: string,
    handlers: Parameters<SessionClient['watchSession']>[2],
  ) {
    return this.sessionClient.watchSession(identity, sessionId, handlers);
  }

  private requireProfessor(identity: CallerIdentity) {
    if (identity.role !== 'professor') {
      throw new ForbiddenException('acces permis doar profesorilor');
    }
  }

  private requireStudent(identity: CallerIdentity) {
    if (identity.role !== 'student') {
      throw new ForbiddenException('acces permis doar studentilor');
    }
  }
}
