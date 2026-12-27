export type CallerIdentity = {
  userId: string;
  role: string;
};

export type SessionParticipant = {
  userId: string;
  displayName: string;
};

export type LiveOption = {
  id: string;
  text: string;
};

export type LiveQuestion = {
  position: number;
  text: string;
  type: string;
  options: LiveOption[];
  deadlineAt?: string;
};

export type CreatedSession = {
  sessionId: string;
  joinCode: string;
  state: string;
};

export type SessionDetails = {
  sessionId: string;
  joinCode: string;
  state: string;
  participants: SessionParticipant[];
  question?: LiveQuestion;
};

export type JoinedSession = {
  sessionId: string;
  state: string;
};

export type SessionCommandResult = {
  sessionId: string;
  state: string;
  currentQuestionPosition?: number;
};

export type SubmitAnswerResult = {
  accepted: boolean;
};

export type ScheduleSessionInput = {
  quizId: string;
  scheduledAt: string;
  courseId: string;
};

export type ScheduledSessionCreated = {
  sessionId: string;
  state: string;
};

export type ScheduledSessionSummary = {
  sessionId: string;
  quizId: string;
  courseId: string;
  title: string;
  scheduledAt: string;
};

export type ScheduledSessionList = {
  sessions: ScheduledSessionSummary[];
};

export type SessionEvent = {
  sessionId: string;
  type: string;
  state: string;
  joinCode?: string;
  participants: SessionParticipant[];
  question?: LiveQuestion;
};

export type SessionWatchHandlers = {
  onEvent: (event: SessionEvent) => void;
  onError: (error: unknown) => void;
  onEnd: () => void;
};

export type SessionWatch = {
  cancel: () => void;
};

export const SESSION_CLIENT = Symbol('SESSION_CLIENT');

export interface SessionClient {
  createSession(
    identity: CallerIdentity,
    quizId: string,
  ): Promise<CreatedSession>;

  getSession(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<SessionDetails>;

  joinSession(identity: CallerIdentity, code: string): Promise<JoinedSession>;

  startSession(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<SessionCommandResult>;

  closeQuestion(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<SessionCommandResult>;

  submitAnswer(
    identity: CallerIdentity,
    sessionId: string,
    optionIds: string[],
  ): Promise<SubmitAnswerResult>;

  nextQuestion(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<SessionCommandResult>;

  finishSession(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<SessionCommandResult>;

  scheduleSession(
    identity: CallerIdentity,
    input: ScheduleSessionInput,
  ): Promise<ScheduledSessionCreated>;

  openLobby(
    identity: CallerIdentity,
    sessionId: string,
  ): Promise<CreatedSession>;

  listScheduledSessions(
    identity: CallerIdentity,
    courseId?: string,
  ): Promise<ScheduledSessionList>;

  watchSession(
    identity: CallerIdentity,
    sessionId: string,
    handlers: SessionWatchHandlers,
  ): SessionWatch;
}
