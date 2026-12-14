export type CallerIdentity = {
  userId: string;
  role: string;
};

export type Course = {
  id: string;
  name: string;
  enrollmentCode: string;
  professorId: string;
  createdAt?: string;
  updatedAt?: string;
};

export type Group = {
  id: string;
  courseId: string;
  name: string;
  createdAt?: string;
  updatedAt?: string;
};

export type ListCoursesInput = {
  page?: number;
  pageSize?: number;
  professorId?: string;
};

export type CourseList = {
  courses: Course[];
  total: number;
};

export type ListGroupsInput = {
  page?: number;
  pageSize?: number;
};

export type GroupList = {
  groups: Group[];
  total: number;
};

export type CreateCourseInput = {
  name: string;
  professorId: string;
};

export const COURSE_CLIENT = Symbol('COURSE_CLIENT');

export interface CourseClient {
  listCourses(
    identity: CallerIdentity,
    input?: ListCoursesInput,
  ): Promise<CourseList>;

  getCourse(identity: CallerIdentity, courseId: string): Promise<Course>;

  createCourse(
    identity: CallerIdentity,
    input: CreateCourseInput,
  ): Promise<Course>;

  listCourseGroups(
    identity: CallerIdentity,
    courseId: string,
    input?: ListGroupsInput,
  ): Promise<GroupList>;

  createGroup(
    identity: CallerIdentity,
    courseId: string,
    name: string,
  ): Promise<Group>;
}
