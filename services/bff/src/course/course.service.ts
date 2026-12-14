import { ForbiddenException, Inject, Injectable } from '@nestjs/common';
import {
  CallerIdentity,
  COURSE_CLIENT,
  CourseClient,
  CreateCourseInput,
  ListCoursesInput,
  ListGroupsInput,
} from './course.client';

@Injectable()
export class CourseService {
  constructor(
    @Inject(COURSE_CLIENT) private readonly courseClient: CourseClient,
  ) {}

  listCourses(identity: CallerIdentity, input?: ListCoursesInput) {
    this.requireCourseReader(identity);
    return this.courseClient.listCourses(identity, {
      page: input?.page,
      pageSize: input?.pageSize,
      professorId:
        identity.role === 'administrator' ? input?.professorId : undefined,
    });
  }

  getCourse(identity: CallerIdentity, courseId: string) {
    this.requireCourseReader(identity);
    return this.courseClient.getCourse(identity, courseId);
  }

  createCourse(identity: CallerIdentity, input: CreateCourseInput) {
    this.requireAdministrator(identity);
    return this.courseClient.createCourse(identity, input);
  }

  listCourseGroups(
    identity: CallerIdentity,
    courseId: string,
    input?: ListGroupsInput,
  ) {
    this.requireAdministrator(identity);
    return this.courseClient.listCourseGroups(identity, courseId, input);
  }

  createGroup(identity: CallerIdentity, courseId: string, name: string) {
    this.requireAdministrator(identity);
    return this.courseClient.createGroup(identity, courseId, name);
  }

  private requireCourseReader(identity: CallerIdentity) {
    if (
      identity.role !== 'administrator' &&
      identity.role !== 'professor'
    ) {
      throw new ForbiddenException(
        'acces permis doar administratorilor si profesorilor',
      );
    }
  }

  private requireAdministrator(identity: CallerIdentity) {
    if (identity.role !== 'administrator') {
      throw new ForbiddenException('acces permis doar administratorilor');
    }
  }
}
