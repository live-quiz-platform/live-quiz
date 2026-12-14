import {
  ConflictException,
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
import { COURSE_CLIENT, CourseClient } from '../src/course/course.client';
import { IDENTITY_CLIENT } from '../src/identity/identity.client';
import { QUIZ_BANK_CLIENT } from '../src/quiz-bank/quiz-bank.client';

const SECRET = 'local-development-secret-do-not-use-in-production';

describe('Courses HTTP (e2e)', () => {
  let app: INestApplication;

  const courseClient: jest.Mocked<CourseClient> = {
    listCourses: jest.fn(),
    getCourse: jest.fn(),
    createCourse: jest.fn(),
    listCourseGroups: jest.fn(),
    createGroup: jest.fn(),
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

  const admin = { userId: 'admin-1', role: 'administrator' };
  const teacher = { userId: 'teacher-1', role: 'professor' };
  const student = { userId: 'student-1', role: 'student' };

  const sampleCourse = {
    id: 'course-1',
    name: 'Sisteme Distribuite',
    enrollmentCode: 'AB12CD34',
    professorId: teacher.userId,
    createdAt: '2026-12-01T10:00:00Z',
    updatedAt: '2026-12-01T10:00:00Z',
  };

  const sampleGroup = {
    id: 'group-1',
    courseId: sampleCourse.id,
    name: 'Grupa 101',
    createdAt: '2026-12-01T11:00:00Z',
    updatedAt: '2026-12-01T11:00:00Z',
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

  it('rejects course list without a Bearer token', async () => {
    await request(app.getHttpServer()).get('/api/courses').expect(401);
  });

  it('lets a professor list their courses', async () => {
    courseClient.listCourses.mockResolvedValue({
      courses: [sampleCourse],
      total: 1,
    });

    await request(app.getHttpServer())
      .get('/api/courses?page=1&pageSize=20')
      .set('Authorization', authHeader(teacher))
      .expect(200)
      .expect({ courses: [sampleCourse], total: 1 });

    expect(courseClient.listCourses).toHaveBeenCalledWith(teacher, {
      page: 1,
      pageSize: 20,
      professorId: undefined,
    });
  });

  it('does not expose the admin course list to a student', async () => {
    await request(app.getHttpServer())
      .get('/api/courses')
      .set('Authorization', authHeader(student))
      .expect(403);

    expect(courseClient.listCourses).not.toHaveBeenCalled();
  });

  it('lets an administrator create and list courses', async () => {
    courseClient.createCourse.mockResolvedValue(sampleCourse);
    courseClient.listCourses.mockResolvedValue({
      courses: [sampleCourse],
      total: 1,
    });

    await request(app.getHttpServer())
      .post('/api/courses')
      .set('Authorization', authHeader(admin))
      .send({ name: 'Sisteme Distribuite', professorId: teacher.userId })
      .expect(201)
      .expect(sampleCourse);

    await request(app.getHttpServer())
      .get('/api/courses?professorId=teacher-1')
      .set('Authorization', authHeader(admin))
      .expect(200)
      .expect({ courses: [sampleCourse], total: 1 });

    expect(courseClient.createCourse).toHaveBeenCalledWith(admin, {
      name: 'Sisteme Distribuite',
      professorId: teacher.userId,
    });
    expect(courseClient.listCourses).toHaveBeenCalledWith(admin, {
      page: undefined,
      pageSize: undefined,
      professorId: 'teacher-1',
    });
  });

  it('returns one course for an administrator', async () => {
    courseClient.getCourse.mockResolvedValue(sampleCourse);

    await request(app.getHttpServer())
      .get(`/api/courses/${sampleCourse.id}`)
      .set('Authorization', authHeader(admin))
      .expect(200)
      .expect(sampleCourse);

    expect(courseClient.getCourse).toHaveBeenCalledWith(admin, sampleCourse.id);
  });

  it('does not return enrollment codes to a student', async () => {
    await request(app.getHttpServer())
      .get(`/api/courses/${sampleCourse.id}`)
      .set('Authorization', authHeader(student))
      .expect(403);

    expect(courseClient.getCourse).not.toHaveBeenCalled();
  });

  it('lets an administrator create and list groups for a course', async () => {
    courseClient.createGroup.mockResolvedValue(sampleGroup);
    courseClient.listCourseGroups.mockResolvedValue({
      groups: [sampleGroup],
      total: 1,
    });

    await request(app.getHttpServer())
      .post(`/api/courses/${sampleCourse.id}/groups`)
      .set('Authorization', authHeader(admin))
      .send({ name: 'Grupa 101' })
      .expect(201)
      .expect(sampleGroup);

    await request(app.getHttpServer())
      .get(`/api/courses/${sampleCourse.id}/groups`)
      .set('Authorization', authHeader(admin))
      .expect(200)
      .expect({ groups: [sampleGroup], total: 1 });

    expect(courseClient.createGroup).toHaveBeenCalledWith(
      admin,
      sampleCourse.id,
      'Grupa 101',
    );
    expect(courseClient.listCourseGroups).toHaveBeenCalledWith(
      admin,
      sampleCourse.id,
      { page: undefined, pageSize: undefined },
    );
  });

  it('forbids a student from creating a course', async () => {
    await request(app.getHttpServer())
      .post('/api/courses')
      .set('Authorization', authHeader(student))
      .send({ name: 'Curs Student', professorId: teacher.userId })
      .expect(403);

    expect(courseClient.createCourse).not.toHaveBeenCalled();
  });

  it('forbids a professor from creating a course', async () => {
    await request(app.getHttpServer())
      .post('/api/courses')
      .set('Authorization', authHeader(teacher))
      .send({ name: 'Curs Profesor', professorId: teacher.userId })
      .expect(403);

    expect(courseClient.createCourse).not.toHaveBeenCalled();
  });

  it('returns 400 when create course is missing professorId', async () => {
    await request(app.getHttpServer())
      .post('/api/courses')
      .set('Authorization', authHeader(admin))
      .send({ name: 'Sisteme Distribuite' })
      .expect(400);

    expect(courseClient.createCourse).not.toHaveBeenCalled();
  });

  it('maps a duplicate course name to 409', async () => {
    courseClient.createCourse.mockRejectedValue(
      new ConflictException('numele cursului exista deja'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/courses')
      .set('Authorization', authHeader(admin))
      .send({ name: 'Sisteme Distribuite', professorId: teacher.userId })
      .expect(409);

    expect(response.body.message).toBe('numele cursului exista deja');
  });

  it('maps an inactive professor to 412', async () => {
    courseClient.createCourse.mockRejectedValue(
      new PreconditionFailedException(
        'profesorul asignat este inactiv sau nu are rolul professor',
      ),
    );

    const response = await request(app.getHttpServer())
      .post('/api/courses')
      .set('Authorization', authHeader(admin))
      .send({ name: 'Sisteme Distribuite', professorId: teacher.userId })
      .expect(412);

    expect(response.body.message).toBe(
      'profesorul asignat este inactiv sau nu are rolul professor',
    );
  });

  it('maps a missing course to 404 when listing groups', async () => {
    courseClient.listCourseGroups.mockRejectedValue(
      new NotFoundException('cursul nu exista'),
    );

    const response = await request(app.getHttpServer())
      .get('/api/courses/missing-course/groups')
      .set('Authorization', authHeader(admin))
      .expect(404);

    expect(response.body.message).toBe('cursul nu exista');
  });

  it('maps a permission error from course service to 403', async () => {
    courseClient.listCourses.mockRejectedValue(
      new ForbiddenException('acces permis doar administratorilor'),
    );

    const response = await request(app.getHttpServer())
      .get('/api/courses')
      .set('Authorization', authHeader(admin))
      .expect(403);

    expect(response.body.message).toBe('acces permis doar administratorilor');
  });
});
