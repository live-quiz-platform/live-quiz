import { INestApplication, ValidationPipe } from '@nestjs/common';
import { Test, TestingModule } from '@nestjs/testing';
import { sign } from 'jsonwebtoken';
import request = require('supertest');
import { AppModule } from '../src/app.module';
import { IDENTITY_CLIENT } from '../src/identity/identity.client';
import { QUIZ_BANK_CLIENT } from '../src/quiz-bank/quiz-bank.client';

const SECRET = 'local-development-secret-do-not-use-in-production';

describe('BFF skeleton (e2e)', () => {
  let app: INestApplication;

  const quizBankClient = {
    listQuestions: jest.fn().mockResolvedValue({ questions: [], total: 0 }),
    getQuestion: jest.fn(),
    createQuestion: jest.fn().mockResolvedValue({
      id: 'q1',
      ownerId: 'teacher-1',
      type: 'SINGLE_CHOICE',
      text: '2+2?',
      options: [],
      tags: [],
    }),
    updateQuestion: jest.fn(),
    deleteQuestion: jest.fn(),
    exportQuestions: jest.fn(),
    importQuestions: jest.fn(),
    listQuizzes: jest.fn().mockResolvedValue({ quizzes: [], total: 0 }),
    getQuiz: jest.fn().mockResolvedValue({
      id: 'demo',
      ownerId: 'teacher-1',
      title: 'Demo',
      questions: [],
      settings: { timePerQuestionSeconds: 30, speedBonusEnabled: false },
    }),
    createQuiz: jest.fn().mockResolvedValue({
      id: 'quiz-1',
      ownerId: 'teacher-1',
      title: 'Seminar',
      questions: [],
      settings: { timePerQuestionSeconds: 30, speedBonusEnabled: false },
    }),
    updateQuizTitle: jest.fn(),
    addQuestionToQuiz: jest.fn(),
    removeQuestionFromQuiz: jest.fn(),
    reorderQuizQuestions: jest.fn(),
    updateQuizSettings: jest.fn(),
    deleteQuiz: jest.fn(),
  };

  function authHeader() {
    const token = sign({ role: 'professor' }, SECRET, {
      algorithm: 'HS256',
      subject: 'teacher-1',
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
    jest.clearAllMocks();
    quizBankClient.listQuestions.mockResolvedValue({ questions: [], total: 0 });
  });

  it('GET /api/health returns ok', async () => {
    await request(app.getHttpServer())
      .get('/api/health')
      .expect(200)
      .expect({ status: 'ok', service: 'bff' });
  });

  it('wires quiz-bank list questions through the service layer', async () => {
    await request(app.getHttpServer())
      .get('/api/questions')
      .set('Authorization', authHeader())
      .expect(200)
      .expect({ questions: [], total: 0 });

    expect(quizBankClient.listQuestions).toHaveBeenCalled();
  });
});
