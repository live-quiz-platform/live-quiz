import {
  ConflictException,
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

describe('Questions HTTP (e2e)', () => {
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

  const validCreateBody = {
    type: 'SINGLE_CHOICE',
    text: '2+2?',
    options: [
      { text: '3', isCorrect: false },
      { text: '4', isCorrect: true },
    ],
    difficulty: 'EASY',
    tags: ['math'],
  };

  const teacherIdentity = {
    userId: 'teacher-1',
    role: 'professor',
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

  it('rejects quiz-bank routes without a Bearer token', async () => {
    await request(app.getHttpServer()).get('/api/questions').expect(401);
  });

  it('GET /api/questions returns the question list', async () => {
    quizBankClient.listQuestions.mockResolvedValue({
      questions: [
        {
          id: 'q1',
          ownerId: teacherIdentity.userId,
          type: 'SINGLE_CHOICE',
          text: '2+2?',
          options: [
            { id: 'o1', text: '3', isCorrect: false },
            { id: 'o2', text: '4', isCorrect: true },
          ],
          difficulty: 'EASY',
          tags: ['math'],
        },
      ],
      total: 1,
    });

    const response = await request(app.getHttpServer())
      .get('/api/questions')
      .set('Authorization', authHeader())
      .expect(200);

    expect(response.body).toEqual({
      questions: [
        expect.objectContaining({
          id: 'q1',
          text: '2+2?',
          type: 'SINGLE_CHOICE',
        }),
      ],
      total: 1,
    });
    expect(quizBankClient.listQuestions).toHaveBeenCalledWith(teacherIdentity, {
      page: undefined,
      pageSize: undefined,
      text: undefined,
      tag: undefined,
      difficulty: undefined,
    });
  });

  it('GET /api/questions forwards page and pageSize query params', async () => {
    quizBankClient.listQuestions.mockResolvedValue({
      questions: [],
      total: 0,
    });

    await request(app.getHttpServer())
      .get('/api/questions')
      .set('Authorization', authHeader())
      .query({ page: 2, pageSize: 10 })
      .expect(200);

    expect(quizBankClient.listQuestions).toHaveBeenCalledWith(teacherIdentity, {
      page: 2,
      pageSize: 10,
      text: undefined,
      tag: undefined,
      difficulty: undefined,
    });
  });

  it('GET /api/questions/:id returns one question', async () => {
    quizBankClient.getQuestion.mockResolvedValue({
      id: 'q1',
      ownerId: teacherIdentity.userId,
      type: 'SINGLE_CHOICE',
      text: '2+2?',
      options: [],
      tags: [],
    });

    const response = await request(app.getHttpServer())
      .get('/api/questions/q1')
      .set('Authorization', authHeader())
      .expect(200);

    expect(response.body).toEqual(expect.objectContaining({ id: 'q1' }));
    expect(quizBankClient.getQuestion).toHaveBeenCalledWith(
      teacherIdentity,
      'q1',
    );
  });

  it('POST /api/questions creates a question and returns 201', async () => {
    quizBankClient.createQuestion.mockResolvedValue({
      id: 'q1',
      ownerId: teacherIdentity.userId,
      type: 'SINGLE_CHOICE',
      text: '2+2?',
      options: [
        { id: 'o1', text: '3', isCorrect: false },
        { id: 'o2', text: '4', isCorrect: true },
      ],
      difficulty: 'EASY',
      tags: ['math'],
    });

    const response = await request(app.getHttpServer())
      .post('/api/questions')
      .set('Authorization', authHeader())
      .send(validCreateBody)
      .expect(201);

    expect(response.body).toEqual(
      expect.objectContaining({
        id: 'q1',
        text: '2+2?',
        type: 'SINGLE_CHOICE',
      }),
    );
    expect(quizBankClient.createQuestion).toHaveBeenCalledWith(
      teacherIdentity,
      expect.objectContaining({
        type: 'SINGLE_CHOICE',
        text: '2+2?',
      }),
    );
  });

  it('PUT /api/questions/:id updates a question', async () => {
    quizBankClient.updateQuestion.mockResolvedValue({
      id: 'q1',
      ownerId: teacherIdentity.userId,
      type: 'MULTIPLE_CHOICE',
      text: 'Prime?',
      options: [],
      tags: [],
    });

    await request(app.getHttpServer())
      .put('/api/questions/q1')
      .set('Authorization', authHeader())
      .send({
        type: 'MULTIPLE_CHOICE',
        text: 'Prime?',
        options: [
          { text: '2', isCorrect: true },
          { text: '3', isCorrect: true },
          { text: '4', isCorrect: false },
        ],
      })
      .expect(200);

    expect(quizBankClient.updateQuestion).toHaveBeenCalledWith(
      teacherIdentity,
      'q1',
      expect.objectContaining({ type: 'MULTIPLE_CHOICE' }),
    );
  });

  it('DELETE /api/questions/:id returns 204', async () => {
    quizBankClient.deleteQuestion.mockResolvedValue(undefined);

    await request(app.getHttpServer())
      .delete('/api/questions/q1')
      .set('Authorization', authHeader())
      .expect(204);

    expect(quizBankClient.deleteQuestion).toHaveBeenCalledWith(
      teacherIdentity,
      'q1',
    );
  });

  it('maps quiz-bank NOT_FOUND to HTTP 404', async () => {
    quizBankClient.createQuestion.mockRejectedValue(
      new NotFoundException('intrebarea nu exista'),
    );

    await request(app.getHttpServer())
      .post('/api/questions')
      .set('Authorization', authHeader())
      .send(validCreateBody)
      .expect(404);
  });

  it('maps quiz-bank ALREADY_EXISTS to HTTP 409', async () => {
    quizBankClient.createQuestion.mockRejectedValue(
      new ConflictException('intrebarea exista deja in quiz'),
    );

    await request(app.getHttpServer())
      .post('/api/questions')
      .set('Authorization', authHeader())
      .send(validCreateBody)
      .expect(409);
  });

  it('rejects invalid create payloads with 400', async () => {
    await request(app.getHttpServer())
      .post('/api/questions')
      .set('Authorization', authHeader())
      .send({
        type: 'SINGLE_CHOICE',
        text: '',
        options: [{ text: 'only-one', isCorrect: true }],
      })
      .expect(400);

    expect(quizBankClient.createQuestion).not.toHaveBeenCalled();
  });
  it('GET /api/questions forwards text/tag/difficulty filters', async () => {
    quizBankClient.listQuestions.mockResolvedValue({ questions: [], total: 0 });

    await request(app.getHttpServer())
      .get('/api/questions')
      .set('Authorization', authHeader())
      .query({ text: 'alg', tag: 'mate', difficulty: 'EASY' })
      .expect(200);

    expect(quizBankClient.listQuestions).toHaveBeenCalledWith(teacherIdentity, {
      page: undefined,
      pageSize: undefined,
      text: 'alg',
      tag: 'mate',
      difficulty: 'EASY',
    });
  });

  it('GET /api/questions/export returns json payload', async () => {
    quizBankClient.exportQuestions.mockResolvedValue('[]');

    await request(app.getHttpServer())
      .get('/api/questions/export')
      .set('Authorization', authHeader())
      .expect(200)
      .expect({ json: '[]' });
  });

  it('POST /api/questions/import forwards json body', async () => {
    quizBankClient.importQuestions.mockResolvedValue({ imported: 1, errors: [] });

    await request(app.getHttpServer())
      .post('/api/questions/import')
      .set('Authorization', authHeader())
      .send({ json: '[]' })
      .expect(201);

    expect(quizBankClient.importQuestions).toHaveBeenCalledWith(
      teacherIdentity,
      '[]',
    );
  });

});
