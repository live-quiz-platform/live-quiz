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
import { COURSE_CLIENT, CourseClient } from '../src/course/course.client';
import { IDENTITY_CLIENT } from '../src/identity/identity.client';
import { QUIZ_BANK_CLIENT } from '../src/quiz-bank/quiz-bank.client';

const SECRET = 'local-development-secret-do-not-use-in-production';

describe('Courses HTTP (e2e)', () => {
  let app: INestApplication;

  const courseClient: jest.Mocked<CourseClient> = {
    listCourses: jest.fn(),
    createCourse: jest.fn(),
    createGroup: jest.fn(),
    listCourseGroups: jest.fn(),
    enrollStudent: jest.fn(),
    listStudentCourses: jest.fn(),
    listStudentGroups: jest.fn(),
  };

  const identityClient = {
    register: jest.fn(),
    login: jest.fn(),
    refreshToken: jest.fn(),
    logout: jest.fn(),
    setAccountStatus: jest.fn(),
    setUserRole: jest.fn(),
    listUsers: jest.fn(),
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
    expect(courseClient.listStudentCourses).not.toHaveBeenCalled();
  });

  it('does not expose the admin course list to a student', async () => {
    await request(app.getHttpServer())
      .get('/api/courses')
      .set('Authorization', authHeader(student))
      .expect(403);

    expect(courseClient.listCourses).not.toHaveBeenCalled();
  });

  it('lets a student list enrolled courses and groups', async () => {
    const enrolledCourse = {
      id: sampleCourse.id,
      name: sampleCourse.name,
      professorId: sampleCourse.professorId,
      createdAt: sampleCourse.createdAt,
      updatedAt: sampleCourse.updatedAt,
    };
    courseClient.listStudentCourses.mockResolvedValue({
      courses: [enrolledCourse],
      total: 1,
    });
    courseClient.listStudentGroups.mockResolvedValue({
      groups: [sampleGroup],
      total: 1,
    });

    await request(app.getHttpServer())
      .get('/api/me/courses')
      .set('Authorization', authHeader(student))
      .expect(200)
      .expect({ courses: [enrolledCourse], total: 1 });

    await request(app.getHttpServer())
      .get('/api/me/groups')
      .set('Authorization', authHeader(student))
      .expect(200)
      .expect({ groups: [sampleGroup], total: 1 });

    expect(courseClient.listStudentCourses).toHaveBeenCalledWith(student, {
      page: 1,
      pageSize: 20,
    });
    expect(courseClient.listStudentGroups).toHaveBeenCalledWith(student, {
      page: 1,
      pageSize: 20,
    });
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
      .get('/api/courses')
      .set('Authorization', authHeader(admin))
      .expect(200)
      .expect({ courses: [sampleCourse], total: 1 });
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
  });

  it('lets an administrator list teachers for the create-course form', async () => {
    identityClient.listUsers.mockResolvedValue({
      users: [
        {
          userId: teacher.userId,
          email: 'prof@example.com',
          displayName: 'Prof One',
          role: 'professor',
          isActive: true,
        },
      ],
      total: 1,
    });

    await request(app.getHttpServer())
      .get('/api/admin/professors')
      .set('Authorization', authHeader(admin))
      .expect(200)
      .expect({
        professors: [
          {
            userId: teacher.userId,
            email: 'prof@example.com',
            displayName: 'Prof One',
            isActive: true,
          },
        ],
        total: 1,
      });

    expect(identityClient.listUsers).toHaveBeenCalledWith(admin, {
      role: 'professor',
      page: 1,
      pageSize: 100,
    });
  });

  it('enrolls a student with a valid course code', async () => {
    courseClient.enrollStudent.mockResolvedValue({
      courseId: sampleCourse.id,
      courseName: sampleCourse.name,
      studentId: student.userId,
      enrolledAt: '2026-12-14T10:00:00Z',
    });

    await request(app.getHttpServer())
      .post('/api/courses/enrollments')
      .set('Authorization', authHeader(student))
      .send({ enrollmentCode: 'AB12CD34' })
      .expect(201)
      .expect({
        courseId: sampleCourse.id,
        courseName: sampleCourse.name,
        studentId: student.userId,
        enrolledAt: '2026-12-14T10:00:00Z',
      });
  });

  it('returns a clear error when the enrollment code is wrong', async () => {
    courseClient.enrollStudent.mockRejectedValue(
      new NotFoundException('cod de inscriere invalid'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/courses/enrollments')
      .set('Authorization', authHeader(student))
      .send({ enrollmentCode: 'ZZZZZZZZ' })
      .expect(404);

    expect(response.body.message).toBe('cod de inscriere invalid');
  });

  it('returns a clear error when the student is already enrolled', async () => {
    courseClient.enrollStudent.mockRejectedValue(
      new ConflictException('studentul este deja inscris la acest curs'),
    );

    const response = await request(app.getHttpServer())
      .post('/api/courses/enrollments')
      .set('Authorization', authHeader(student))
      .send({ enrollmentCode: 'AB12CD34' })
      .expect(409);

    expect(response.body.message).toBe(
      'studentul este deja inscris la acest curs',
    );
  });

  it('forbids a student from creating a course', async () => {
    await request(app.getHttpServer())
      .post('/api/courses')
      .set('Authorization', authHeader(student))
      .send({ name: 'Curs Student', professorId: teacher.userId })
      .expect(403);
  });
});
