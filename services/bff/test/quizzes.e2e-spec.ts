import {
  INestApplication,
  NotFoundException,
  ValidationPipe,
} from '@nestjs/common';
import { Test, TestingModule } from '@nestjs/testing';
import { sign } from 'jsonwebtoken';
import request = require('supertest');
import { AppModule } from '../src/app.module';
import { IDENTITY_CLIENT } from '../src/identity/identity.client';
import {
  QUIZ_BANK_CLIENT,
  QuizBankClient,
} from '../src/quiz-bank/quiz-bank.client';

const SECRET = 'local-development-secret-do-not-use-in-production';

describe('Quizzes HTTP (e2e)', () => {
  let app: INestApplication;

  const quizBankClient: jest.Mocked<QuizBankClient> = {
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

  const teacherIdentity = {
    userId: 'teacher-1',
    role: 'professor',
  };

  const sampleQuiz = {
    id: 'quiz-1',
    ownerId: teacherIdentity.userId,
    title: 'Seminar 1',
    questions: [
      {
        position: 1,
        sourceQuestionId: 'q1',
        type: 'SINGLE_CHOICE' as const,
        text: '2+2?',
        options: [
          { id: 'o1', text: '3', isCorrect: false },
          { id: 'o2', text: '4', isCorrect: true },
        ],
        difficulty: 'EASY' as const,
        tags: ['math'],
      },
    ],
    settings: {
      timePerQuestionSeconds: 45,
      speedBonusEnabled: true,
    },
  };

  function authHeader() {
    const token = sign({ role: teacherIdentity.role }, SECRET, {
      algorithm: 'HS256',
      subject: teacherIdentity.userId,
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
      .useValue({
        register: jest.fn(),
        login: jest.fn(),
        refreshToken: jest.fn(),
        logout: jest.fn(),
        setAccountStatus: jest.fn(),
        setUserRole: jest.fn(),
      })
      .overrideProvider(QUIZ_BANK_CLIENT)
      .useValue(quizBankClient)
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
    Object.values(quizBankClient).forEach((fn) => fn.mockReset());
  });

  it('rejects quiz routes without a Bearer token', async () => {
    await request(app.getHttpServer()).get('/api/quizzes/quiz-1').expect(401);
  });

  it('GET /api/quizzes lists quizzes for the teacher', async () => {
    quizBankClient.listQuizzes.mockResolvedValue({
      quizzes: [sampleQuiz],
      total: 1,
    });

    const response = await request(app.getHttpServer())
      .get('/api/quizzes')
      .set('Authorization', authHeader())
      .query({ page: 1, pageSize: 10 })
      .expect(200);

    expect(response.body).toEqual({
      quizzes: [expect.objectContaining({ id: 'quiz-1' })],
      total: 1,
    });
    expect(quizBankClient.listQuizzes).toHaveBeenCalledWith(
      teacherIdentity,
      1,
      10,
    );
  });

  it('GET /api/quizzes/:id returns a quiz', async () => {
    quizBankClient.getQuiz.mockResolvedValue(sampleQuiz);

    const response = await request(app.getHttpServer())
      .get('/api/quizzes/quiz-1')
      .set('Authorization', authHeader())
      .expect(200);

    expect(response.body).toEqual(
      expect.objectContaining({
        id: 'quiz-1',
        title: 'Seminar 1',
      }),
    );
    expect(quizBankClient.getQuiz).toHaveBeenCalledWith(
      teacherIdentity,
      'quiz-1',
    );
  });

  it('GET /api/quizzes/:id maps NOT_FOUND to 404', async () => {
    quizBankClient.getQuiz.mockRejectedValue(
      new NotFoundException('quiz-ul nu exista'),
    );

    await request(app.getHttpServer())
      .get('/api/quizzes/missing')
      .set('Authorization', authHeader())
      .expect(404);
  });

  it('POST /api/quizzes creates a quiz and returns 201', async () => {
    quizBankClient.createQuiz.mockResolvedValue(sampleQuiz);

    const response = await request(app.getHttpServer())
      .post('/api/quizzes')
      .set('Authorization', authHeader())
      .send({
        title: 'Seminar 1',
        questionIds: ['q1'],
        settings: {
          timePerQuestionSeconds: 45,
          speedBonusEnabled: true,
        },
      })
      .expect(201);

    expect(response.body).toEqual(
      expect.objectContaining({
        id: 'quiz-1',
        title: 'Seminar 1',
      }),
    );
    expect(quizBankClient.createQuiz).toHaveBeenCalledWith(
      teacherIdentity,
      expect.objectContaining({
        title: 'Seminar 1',
        questionIds: ['q1'],
      }),
    );
  });

  it('PATCH /api/quizzes/:id updates the title', async () => {
    quizBankClient.updateQuizTitle.mockResolvedValue({
      ...sampleQuiz,
      title: 'Updated',
    });

    await request(app.getHttpServer())
      .patch('/api/quizzes/quiz-1')
      .set('Authorization', authHeader())
      .send({ title: 'Updated' })
      .expect(200);

    expect(quizBankClient.updateQuizTitle).toHaveBeenCalledWith(
      teacherIdentity,
      'quiz-1',
      'Updated',
    );
  });

  it('POST /api/quizzes/:id/questions adds a question', async () => {
    quizBankClient.addQuestionToQuiz.mockResolvedValue(sampleQuiz);

    await request(app.getHttpServer())
      .post('/api/quizzes/quiz-1/questions')
      .set('Authorization', authHeader())
      .send({ questionId: 'q2' })
      .expect(201);

    expect(quizBankClient.addQuestionToQuiz).toHaveBeenCalledWith(
      teacherIdentity,
      'quiz-1',
      'q2',
    );
  });

  it('rejects invalid create quiz payloads with 400', async () => {
    await request(app.getHttpServer())
      .post('/api/quizzes')
      .set('Authorization', authHeader())
      .send({
        title: '',
        questionIds: [],
      })
      .expect(400);

    expect(quizBankClient.createQuiz).not.toHaveBeenCalled();
  });
});
