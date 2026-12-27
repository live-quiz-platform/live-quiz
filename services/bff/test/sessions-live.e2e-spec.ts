import { INestApplication, ValidationPipe } from '@nestjs/common';
import { Test, TestingModule } from '@nestjs/testing';
import { sign } from 'jsonwebtoken';
import { AddressInfo } from 'net';
import { AppModule } from '../src/app.module';
import { COURSE_CLIENT } from '../src/course/course.client';
import { IDENTITY_CLIENT } from '../src/identity/identity.client';
import { QUIZ_BANK_CLIENT } from '../src/quiz-bank/quiz-bank.client';
import {
  SESSION_CLIENT,
  SessionClient,
  SessionEvent,
  SessionWatchHandlers,
} from '../src/session/session.client';

const SECRET = 'local-development-secret-do-not-use-in-production';

describe('Sessions WebSocket (e2e)', () => {
  let app: INestApplication;
  let port: number;

  const sessionClient: jest.Mocked<SessionClient> = {
    createSession: jest.fn(),
    getSession: jest.fn(),
    joinSession: jest.fn(),
    startSession: jest.fn(),
    closeQuestion: jest.fn(),
    submitAnswer: jest.fn(),
    nextQuestion: jest.fn(),
    finishSession: jest.fn(),
    scheduleSession: jest.fn(),
    openLobby: jest.fn(),
    listScheduledSessions: jest.fn(),
    watchSession: jest.fn(),
  };

  const identityClient = {
    register: jest.fn(),
    login: jest.fn(),
    refreshToken: jest.fn(),
    logout: jest.fn(),
    setAccountStatus: jest.fn(),
    setUserRole: jest.fn(),
  };

  const quizBankClient = {
    listQuestions: jest.fn(),
    getQuestion: jest.fn(),
    createQuestion: jest.fn(),
    updateQuestion: jest.fn(),
    deleteQuestion: jest.fn(),
    exportQuestions: jest.fn(),
    importQuestions: jest.fn(),
    listQuizzes: jest.fn(),
    getQuiz: jest.fn(),
    createQuiz: jest.fn(),
    updateQuizTitle: jest.fn(),
    addQuestionToQuiz: jest.fn(),
    removeQuestionFromQuiz: jest.fn(),
    reorderQuizQuestions: jest.fn(),
    updateQuizSettings: jest.fn(),
    deleteQuiz: jest.fn(),
  };

  const courseClient = {
    listCourses: jest.fn(),
    getCourse: jest.fn(),
    createCourse: jest.fn(),
    listCourseGroups: jest.fn(),
    createGroup: jest.fn(),
  };

  const teacher = { userId: 'teacher-1', role: 'professor' };
  const student = { userId: 'student-1', role: 'student' };

  const snapshot: SessionEvent = {
    sessionId: 'session-1',
    type: 'snapshot',
    state: 'lobby',
    joinCode: 'AB3DEF',
    participants: [],
  };

  const joined: SessionEvent = {
    sessionId: 'session-1',
    type: 'participant_joined',
    state: 'lobby',
    joinCode: 'AB3DEF',
    participants: [{ userId: 'student-1', displayName: 'Ana' }],
  };

  function tokenFor(identity: { userId: string; role: string }) {
    return sign({ role: identity.role }, SECRET, {
      algorithm: 'HS256',
      subject: identity.userId,
      expiresIn: 3600,
    });
  }

  function emitWatch(events: SessionEvent[]) {
    sessionClient.watchSession.mockImplementation(
      (
        _identity,
        _sessionId,
        handlers: SessionWatchHandlers,
      ) => {
        queueMicrotask(() => {
          for (const event of events) {
            handlers.onEvent(event);
          }
        });
        return { cancel: jest.fn() };
      },
    );
  }

  const openSockets: WebSocket[] = [];

  function connect(path: string): Promise<{
    socket: WebSocket;
    nextMessage: () => Promise<SessionEvent>;
  }> {
    return new Promise((resolve, reject) => {
      const socket = new WebSocket(`ws://127.0.0.1:${port}${path}`);
      const queued: SessionEvent[] = [];
      const waiters: Array<(event: SessionEvent) => void> = [];

      socket.addEventListener('message', (event) => {
        const payload = JSON.parse(String(event.data)) as SessionEvent;
        const waiter = waiters.shift();
        if (waiter) {
          waiter(payload);
          return;
        }
        queued.push(payload);
      });

      socket.addEventListener('open', () => {
        openSockets.push(socket);
        resolve({
          socket,
          nextMessage: () =>
            new Promise((resolveMessage, rejectMessage) => {
              const queuedEvent = queued.shift();
              if (queuedEvent) {
                resolveMessage(queuedEvent);
                return;
              }

              const timer = setTimeout(
                () =>
                  rejectMessage(
                    new Error('timed out waiting for websocket message'),
                  ),
                2000,
              );
              waiters.push((payload) => {
                clearTimeout(timer);
                resolveMessage(payload);
              });
            }),
        });
      });
      socket.addEventListener('error', () =>
        reject(new Error('websocket failed to open')),
      );
    });
  }

  beforeAll(async () => {
    process.env.IDENTITY_JWT_SECRET = SECRET;

    const moduleFixture: TestingModule = await Test.createTestingModule({
      imports: [AppModule],
    })
      .overrideProvider(IDENTITY_CLIENT)
      .useValue(identityClient)
      .overrideProvider(QUIZ_BANK_CLIENT)
      .useValue(quizBankClient)
      .overrideProvider(COURSE_CLIENT)
      .useValue(courseClient)
      .overrideProvider(SESSION_CLIENT)
      .useValue(sessionClient)
      .compile();

    app = moduleFixture.createNestApplication();
    app.setGlobalPrefix('api');
    app.useGlobalPipes(
      new ValidationPipe({
        whitelist: true,
        forbidNonWhitelisted: true,
        transform: true,
      }),
    );
    await app.listen(0);
    port = (app.getHttpServer().address() as AddressInfo).port;
  });

  afterEach(() => {
    while (openSockets.length > 0) {
      openSockets.pop()?.close();
    }
  });

  afterAll(async () => {
    await app.close();
  });

  beforeEach(() => {
    jest.clearAllMocks();
  });

  it('opens WatchSession for the professor and forwards the snapshot', async () => {
    emitWatch([snapshot]);

    const live = await connect(
      `/api/sessions/session-1/live?token=${tokenFor(teacher)}`,
    );
    await expect(live.nextMessage()).resolves.toEqual(snapshot);
    expect(sessionClient.watchSession).toHaveBeenCalledWith(
      teacher,
      'session-1',
      expect.any(Object),
    );
    live.socket.close();
  });

  it('forwards participant_joined to the connected professor', async () => {
    emitWatch([snapshot, joined]);

    const live = await connect(
      `/api/sessions/session-1/live?token=${tokenFor(teacher)}`,
    );
    await expect(live.nextMessage()).resolves.toEqual(snapshot);
    await expect(live.nextMessage()).resolves.toEqual(joined);
    live.socket.close();
  });

  it('lets a joined student subscribe to the same live stream', async () => {
    emitWatch([
      {
        sessionId: 'session-1',
        type: 'question_opened',
        state: 'question_open',
        participants: [{ userId: 'student-1', displayName: 'Ana' }],
        question: {
          position: 1,
          text: '2+2?',
          type: 'SINGLE_CHOICE',
          options: [
            { id: 'opt-1', text: '3' },
            { id: 'opt-2', text: '4' },
          ],
        },
      },
    ]);

    const live = await connect(
      `/api/sessions/session-1/live?token=${tokenFor(student)}`,
    );
    const event = await live.nextMessage();
    expect(event.type).toBe('question_opened');
    expect(event.question?.options).toEqual([
      { id: 'opt-1', text: '3' },
      { id: 'opt-2', text: '4' },
    ]);
    expect(sessionClient.watchSession).toHaveBeenCalledWith(
      student,
      'session-1',
      expect.any(Object),
    );
    live.socket.close();
  });

  it('rejects a live connection without a JWT', async () => {
    await expect(connect('/api/sessions/session-1/live')).rejects.toThrow(
      'websocket failed to open',
    );
    expect(sessionClient.watchSession).not.toHaveBeenCalled();
  });
});
