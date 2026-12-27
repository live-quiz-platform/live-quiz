import {
  ForbiddenException,
  INestApplication,
  NotFoundException,
  PreconditionFailedException,
  ValidationPipe,
} from '@nestjs/common';
import { Test, TestingModule } from '@nestjs/testing';
import { sign } from 'jsonwebtoken';
import request = require('supertest');
import { AppModule } from '../src/app.module';
import { COURSE_CLIENT } from '../src/course/course.client';
import { IDENTITY_CLIENT } from '../src/identity/identity.client';
import { QUIZ_BANK_CLIENT } from '../src/quiz-bank/quiz-bank.client';
import { SESSION_CLIENT, SessionClient } from '../src/session/session.client';

const SECRET = 'local-development-secret-do-not-use-in-production';

describe('Sessions HTTP (e2e)', () => {
  let app: INestApplication;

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

  const created = {
    sessionId: 'session-1',
    joinCode: 'AB3DEF',
    state: 'lobby',
  };

  const lobby = {
    sessionId: 'session-1',
    joinCode: 'AB3DEF',
    state: 'lobby',
    participants: [],
  };

  function authHeader(identity: { userId: string; role: string }) {
    const token = sign({ role: identity.role }, SECRET, {
      algorithm: 'HS256',
      subject: identity.userId,
      expiresIn: 3600,
    });
    return `Bearer ${token}`;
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
    await app.init();
  });

  afterAll(async () => {
    await app.close();
  });

  beforeEach(() => {
    jest.clearAllMocks();
  });

  it('rejects session create without a Bearer token', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions')
      .send({ quizId: 'quiz-1' })
      .expect(401);
  });

  it('lets a professor create a lobby session from a quiz', async () => {
    sessionClient.createSession.mockResolvedValue(created);

    await request(app.getHttpServer())
      .post('/api/sessions')
      .set('Authorization', authHeader(teacher))
      .send({ quizId: 'quiz-1' })
      .expect(201)
      .expect(created);

    expect(sessionClient.createSession).toHaveBeenCalledWith(teacher, 'quiz-1');
  });

  it('does not let a student create a session', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions')
      .set('Authorization', authHeader(student))
      .send({ quizId: 'quiz-1' })
      .expect(403);

    expect(sessionClient.createSession).not.toHaveBeenCalled();
  });

  it('returns 400 when create session is missing quizId', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions')
      .set('Authorization', authHeader(teacher))
      .send({})
      .expect(400);

    expect(sessionClient.createSession).not.toHaveBeenCalled();
  });

  it('lets the owner professor read lobby state, code and participants', async () => {
    sessionClient.getSession.mockResolvedValue(lobby);

    await request(app.getHttpServer())
      .get('/api/sessions/session-1')
      .set('Authorization', authHeader(teacher))
      .expect(200)
      .expect(lobby);

    expect(sessionClient.getSession).toHaveBeenCalledWith(teacher, 'session-1');
  });

  it('does not expose GET /api/sessions/{id} to a student', async () => {
    await request(app.getHttpServer())
      .get('/api/sessions/session-1')
      .set('Authorization', authHeader(student))
      .expect(403);

    expect(sessionClient.getSession).not.toHaveBeenCalled();
  });

  it('maps a missing quiz to 404', async () => {
    sessionClient.createSession.mockRejectedValue(
      new NotFoundException('quiz not found'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/sessions')
      .set('Authorization', authHeader(teacher))
      .send({ quizId: 'missing-quiz' })
      .expect(404);

    expect(response.body.message).toBe('quiz not found');
  });

  it('maps an empty quiz to 412', async () => {
    sessionClient.createSession.mockRejectedValue(
      new PreconditionFailedException('quiz has no questions'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/sessions')
      .set('Authorization', authHeader(teacher))
      .send({ quizId: 'empty-quiz' })
      .expect(412);

    expect(response.body.message).toBe('quiz has no questions');
  });

  it('maps a permission error from session service to 403', async () => {
    sessionClient.getSession.mockRejectedValue(
      new ForbiddenException('permission denied'),
    );

    const response = await request(app.getHttpServer())
      .get('/api/sessions/session-1')
      .set('Authorization', authHeader(teacher))
      .expect(403);

    expect(response.body.message).toBe('permission denied');
  });

  it('lets a student join a lobby session with a code', async () => {
    sessionClient.joinSession.mockResolvedValue({
      sessionId: 'session-1',
      state: 'lobby',
    });

    await request(app.getHttpServer())
      .post('/api/sessions/join')
      .set('Authorization', authHeader(student))
      .send({ code: 'AB3DEF' })
      .expect(200)
      .expect({ sessionId: 'session-1', state: 'lobby' });

    expect(sessionClient.joinSession).toHaveBeenCalledWith(student, 'AB3DEF');
  });

  it('does not let a professor join with a code', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions/join')
      .set('Authorization', authHeader(teacher))
      .send({ code: 'AB3DEF' })
      .expect(403);

    expect(sessionClient.joinSession).not.toHaveBeenCalled();
  });

  it('returns 400 when join is missing code', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions/join')
      .set('Authorization', authHeader(student))
      .send({})
      .expect(400);

    expect(sessionClient.joinSession).not.toHaveBeenCalled();
  });

  it('maps an unknown join code to 404', async () => {
    sessionClient.joinSession.mockRejectedValue(
      new NotFoundException('session not found'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/sessions/join')
      .set('Authorization', authHeader(student))
      .send({ code: 'ZZZZZZ' })
      .expect(404);

    expect(response.body.message).toBe('session not found');
  });

  it('maps a started session or duplicate join to 412', async () => {
    sessionClient.joinSession.mockRejectedValue(
      new PreconditionFailedException('session is not in lobby'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/sessions/join')
      .set('Authorization', authHeader(student))
      .send({ code: 'AB3DEF' })
      .expect(412);

    expect(response.body.message).toBe('session is not in lobby');
  });

  it('lets the owner professor start, close and advance the session', async () => {
    sessionClient.startSession.mockResolvedValue({
      sessionId: 'session-1',
      state: 'question_open',
      currentQuestionPosition: 1,
    });
    sessionClient.closeQuestion.mockResolvedValue({
      sessionId: 'session-1',
      state: 'question_closed',
    });
    sessionClient.nextQuestion.mockResolvedValue({
      sessionId: 'session-1',
      state: 'question_open',
      currentQuestionPosition: 2,
    });

    await request(app.getHttpServer())
      .post('/api/sessions/session-1/start')
      .set('Authorization', authHeader(teacher))
      .expect(200)
      .expect({
        sessionId: 'session-1',
        state: 'question_open',
        currentQuestionPosition: 1,
      });

    await request(app.getHttpServer())
      .post('/api/sessions/session-1/close-question')
      .set('Authorization', authHeader(teacher))
      .expect(200)
      .expect({ sessionId: 'session-1', state: 'question_closed' });

    await request(app.getHttpServer())
      .post('/api/sessions/session-1/next')
      .set('Authorization', authHeader(teacher))
      .expect(200)
      .expect({
        sessionId: 'session-1',
        state: 'question_open',
        currentQuestionPosition: 2,
      });

    expect(sessionClient.startSession).toHaveBeenCalledWith(
      teacher,
      'session-1',
    );
    expect(sessionClient.closeQuestion).toHaveBeenCalledWith(
      teacher,
      'session-1',
    );
    expect(sessionClient.nextQuestion).toHaveBeenCalledWith(
      teacher,
      'session-1',
    );
  });

  it('does not let a student start the session', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions/session-1/start')
      .set('Authorization', authHeader(student))
      .expect(403);

    expect(sessionClient.startSession).not.toHaveBeenCalled();
  });

  it('maps a start command in the wrong state to 412', async () => {
    sessionClient.startSession.mockRejectedValue(
      new PreconditionFailedException('session is not in lobby'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/sessions/session-1/start')
      .set('Authorization', authHeader(teacher))
      .expect(412);

    expect(response.body.message).toBe('session is not in lobby');
  });

  it('lets a participant submit optionIds and returns accepted without a score', async () => {
    sessionClient.submitAnswer.mockResolvedValue({ accepted: true });

    const response = await request(app.getHttpServer())
      .post('/api/sessions/session-1/answers')
      .set('Authorization', authHeader(student))
      .send({ optionIds: ['opt-1'] })
      .expect(200)
      .expect({ accepted: true });

    expect(response.body.score).toBeUndefined();
    expect(sessionClient.submitAnswer).toHaveBeenCalledWith(student, 'session-1', [
      'opt-1',
    ]);
  });

  it('does not let a professor submit an answer', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions/session-1/answers')
      .set('Authorization', authHeader(teacher))
      .send({ optionIds: ['opt-1'] })
      .expect(403);

    expect(sessionClient.submitAnswer).not.toHaveBeenCalled();
  });

  it('returns 400 when answers are missing optionIds', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions/session-1/answers')
      .set('Authorization', authHeader(student))
      .send({})
      .expect(400);

    expect(sessionClient.submitAnswer).not.toHaveBeenCalled();
  });

  it('maps a late or duplicate answer to 412', async () => {
    sessionClient.submitAnswer.mockRejectedValue(
      new PreconditionFailedException('question is closed'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/sessions/session-1/answers')
      .set('Authorization', authHeader(student))
      .send({ optionIds: ['opt-1'] })
      .expect(412);

    expect(response.body.message).toBe('question is closed');
  });

  it('lets the owner professor finish the session', async () => {
    sessionClient.finishSession.mockResolvedValue({
      sessionId: 'session-1',
      state: 'finished',
    });

    await request(app.getHttpServer())
      .post('/api/sessions/session-1/finish')
      .set('Authorization', authHeader(teacher))
      .expect(200)
      .expect({ sessionId: 'session-1', state: 'finished' });

    expect(sessionClient.finishSession).toHaveBeenCalledWith(
      teacher,
      'session-1',
    );
  });

  it('does not let a student finish the session', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions/session-1/finish')
      .set('Authorization', authHeader(student))
      .expect(403);

    expect(sessionClient.finishSession).not.toHaveBeenCalled();
  });

  it('maps finish before the last question is closed to 412', async () => {
    sessionClient.finishSession.mockRejectedValue(
      new PreconditionFailedException('session is not ready to finish'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/sessions/session-1/finish')
      .set('Authorization', authHeader(teacher))
      .expect(412);

    expect(response.body.message).toBe('session is not ready to finish');
  });

  it('lets a professor schedule a session without a join code', async () => {
    sessionClient.scheduleSession.mockResolvedValue({
      sessionId: 'session-scheduled',
      state: 'scheduled',
    });

    const response = await request(app.getHttpServer())
      .post('/api/sessions/scheduled')
      .set('Authorization', authHeader(teacher))
      .send({
        quizId: 'quiz-1',
        scheduledAt: '2026-12-28T15:00:00.000Z',
        courseId: 'course-1',
      })
      .expect(201)
      .expect({ sessionId: 'session-scheduled', state: 'scheduled' });

    expect(response.body.joinCode).toBeUndefined();
    expect(sessionClient.scheduleSession).toHaveBeenCalledWith(teacher, {
      quizId: 'quiz-1',
      scheduledAt: '2026-12-28T15:00:00.000Z',
      courseId: 'course-1',
    });
  });

  it('does not let a student schedule a session', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions/scheduled')
      .set('Authorization', authHeader(student))
      .send({
        quizId: 'quiz-1',
        scheduledAt: '2026-12-28T15:00:00.000Z',
        courseId: 'course-1',
      })
      .expect(403);

    expect(sessionClient.scheduleSession).not.toHaveBeenCalled();
  });

  it('returns 400 when schedule is missing scheduledAt', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions/scheduled')
      .set('Authorization', authHeader(teacher))
      .send({ quizId: 'quiz-1', courseId: 'course-1' })
      .expect(400);

    expect(sessionClient.scheduleSession).not.toHaveBeenCalled();
  });

  it('maps a past scheduledAt to 412', async () => {
    sessionClient.scheduleSession.mockRejectedValue(
      new PreconditionFailedException('scheduled_at must be in the future'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/sessions/scheduled')
      .set('Authorization', authHeader(teacher))
      .send({
        quizId: 'quiz-1',
        scheduledAt: '2026-12-01T10:00:00.000Z',
        courseId: 'course-1',
      })
      .expect(412);

    expect(response.body.message).toBe('scheduled_at must be in the future');
  });

  it('lets the owner professor open the lobby and receive a join code', async () => {
    sessionClient.openLobby.mockResolvedValue({
      sessionId: 'session-scheduled',
      joinCode: 'AB3DEF',
      state: 'lobby',
    });

    await request(app.getHttpServer())
      .post('/api/sessions/session-scheduled/open-lobby')
      .set('Authorization', authHeader(teacher))
      .expect(200)
      .expect({
        sessionId: 'session-scheduled',
        joinCode: 'AB3DEF',
        state: 'lobby',
      });

    expect(sessionClient.openLobby).toHaveBeenCalledWith(
      teacher,
      'session-scheduled',
    );
  });

  it('does not let a student open the lobby', async () => {
    await request(app.getHttpServer())
      .post('/api/sessions/session-scheduled/open-lobby')
      .set('Authorization', authHeader(student))
      .expect(403);

    expect(sessionClient.openLobby).not.toHaveBeenCalled();
  });

  it('maps opening a session that is not scheduled to 412', async () => {
    sessionClient.openLobby.mockRejectedValue(
      new PreconditionFailedException('session is not scheduled'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/sessions/session-1/open-lobby')
      .set('Authorization', authHeader(teacher))
      .expect(412);

    expect(response.body.message).toBe('session is not scheduled');
  });

  it('lists scheduled sessions for the professor', async () => {
    const listed = {
      sessions: [
        {
          sessionId: 'session-scheduled',
          quizId: 'quiz-1',
          courseId: 'course-1',
          title: 'Seminar quiz',
          scheduledAt: '2026-12-28T15:00:00.000Z',
        },
      ],
    };
    sessionClient.listScheduledSessions.mockResolvedValue(listed);

    await request(app.getHttpServer())
      .get('/api/sessions/scheduled')
      .set('Authorization', authHeader(teacher))
      .expect(200)
      .expect(listed);

    expect(sessionClient.listScheduledSessions).toHaveBeenCalledWith(
      teacher,
      undefined,
    );
  });

  it('filters scheduled sessions by courseId', async () => {
    const listed = {
      sessions: [
        {
          sessionId: 'session-scheduled',
          quizId: 'quiz-1',
          courseId: 'course-1',
          title: 'Seminar quiz',
          scheduledAt: '2026-12-28T15:00:00.000Z',
        },
      ],
    };
    sessionClient.listScheduledSessions.mockResolvedValue(listed);

    await request(app.getHttpServer())
      .get('/api/sessions/scheduled?courseId=course-1')
      .set('Authorization', authHeader(teacher))
      .expect(200)
      .expect(listed);

    expect(sessionClient.listScheduledSessions).toHaveBeenCalledWith(
      teacher,
      'course-1',
    );
  });

  it('does not let a student list scheduled sessions', async () => {
    await request(app.getHttpServer())
      .get('/api/sessions/scheduled')
      .set('Authorization', authHeader(student))
      .expect(403);

    expect(sessionClient.listScheduledSessions).not.toHaveBeenCalled();
  });
});
