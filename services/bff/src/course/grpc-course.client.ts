import { existsSync } from 'fs';
import { join, resolve } from 'path';
import { Injectable, Logger, OnModuleDestroy } from '@nestjs/common';
import { ConfigService } from '@nestjs/config';
import * as grpc from '@grpc/grpc-js';
import * as protoLoader from '@grpc/proto-loader';
import {
  CallerIdentity,
  Course,
  CourseClient,
  CourseList,
  CreateCourseInput,
  Group,
  GroupList,
  ListCoursesInput,
  ListGroupsInput,
} from './course.client';
import { mapCourseGrpcError } from './course-grpc-error.mapper';

type GrpcUnary<TReq, TRes> = (
  request: TReq,
  metadata: grpc.Metadata,
  callback: (error: grpc.ServiceError | null, response: TRes) => void,
) => void;

type ProtoCourse = {
  id?: string;
  name?: string;
  enrollmentCode?: string;
  professorId?: string;
  createdAt?: string;
  updatedAt?: string;
};

type ProtoGroup = {
  id?: string;
  courseId?: string;
  name?: string;
  createdAt?: string;
  updatedAt?: string;
};

type CourseServiceClient = {
  listCourses: GrpcUnary<
    { page?: number; pageSize?: number; professorId?: string },
    { courses?: ProtoCourse[]; total?: number }
  >;
  getCourse: GrpcUnary<{ id: string }, { course?: ProtoCourse }>;
  createCourse: GrpcUnary<
    { name: string; professorId: string },
    { course?: ProtoCourse }
  >;
  listCourseGroups: GrpcUnary<
    { courseId: string; page?: number; pageSize?: number },
    { groups?: ProtoGroup[]; total?: number }
  >;
  createGroup: GrpcUnary<
    { courseId: string; name: string },
    { group?: ProtoGroup }
  >;
  close: () => void;
};

@Injectable()
export class GrpcCourseClient implements CourseClient, OnModuleDestroy {
  private readonly logger = new Logger(GrpcCourseClient.name);
  private client?: CourseServiceClient;

  constructor(private readonly config: ConfigService) {}

  onModuleDestroy() {
    this.client?.close();
  }

  listCourses(
    identity: CallerIdentity,
    input: ListCoursesInput = {},
  ): Promise<CourseList> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.listCourses, identity, {
        page: input.page,
        pageSize: input.pageSize,
        professorId: input.professorId ?? '',
      }),
    ).then((response) => ({
      courses: (response.courses ?? []).map((course) => this.toCourse(course)),
      total: Number(response.total ?? 0),
    }));
  }

  getCourse(identity: CallerIdentity, courseId: string): Promise<Course> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.getCourse, identity, { id: courseId }),
    ).then((response) => this.toCourse(response.course));
  }

  createCourse(
    identity: CallerIdentity,
    input: CreateCourseInput,
  ): Promise<Course> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.createCourse, identity, {
        name: input.name,
        professorId: input.professorId,
      }),
    ).then((response) => this.toCourse(response.course));
  }

  listCourseGroups(
    identity: CallerIdentity,
    courseId: string,
    input: ListGroupsInput = {},
  ): Promise<GroupList> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.listCourseGroups, identity, {
        courseId,
        page: input.page,
        pageSize: input.pageSize,
      }),
    ).then((response) => ({
      groups: (response.groups ?? []).map((group) => this.toGroup(group)),
      total: Number(response.total ?? 0),
    }));
  }

  createGroup(
    identity: CallerIdentity,
    courseId: string,
    name: string,
  ): Promise<Group> {
    const client = this.getClient();
    return this.call(() =>
      this.unary(client, client.createGroup, identity, { courseId, name }),
    ).then((response) => this.toGroup(response.group));
  }

  private async call<T>(action: () => Promise<T>): Promise<T> {
    try {
      return await action();
    } catch (error) {
      mapCourseGrpcError(error);
    }
  }

  private unary<TReq, TRes>(
    client: object,
    method: GrpcUnary<TReq, TRes>,
    identity: CallerIdentity,
    request: TReq,
  ): Promise<TRes> {
    const metadata = new grpc.Metadata();
    metadata.set('x-user-id', identity.userId);
    metadata.set('x-user-role', identity.role);

    return new Promise((resolvePromise, reject) => {
      method.call(client, request, metadata, (error, response) => {
        if (error) {
          reject(error);
          return;
        }
        resolvePromise(response);
      });
    });
  }

  private getClient(): CourseServiceClient {
    this.ensureClient();
    return this.client!;
  }

  private ensureClient() {
    if (this.client) {
      return;
    }

    const url = this.config.getOrThrow<string>('COURSE_GRPC_URL');
    const protoPath = this.resolveProtoPath();
    const loaderOptions: protoLoader.Options = {
      keepCase: false,
      longs: String,
      enums: String,
      defaults: true,
      oneofs: true,
    };

    const coursePackage = grpc.loadPackageDefinition(
      protoLoader.loadSync(protoPath, loaderOptions),
    ) as unknown as {
      course: {
        v1: {
          CourseService: new (
            address: string,
            credentials: grpc.ChannelCredentials,
          ) => CourseServiceClient;
        };
      };
    };

    this.client = new coursePackage.course.v1.CourseService(
      url,
      grpc.credentials.createInsecure(),
    );
    this.logger.log(`Course gRPC client ready (${url})`);
  }

  private resolveProtoPath(): string {
    const configured = this.config.get<string>('COURSE_PROTO_PATH');
    const candidates = [
      configured ? resolve(process.cwd(), configured) : undefined,
      resolve(process.cwd(), 'proto/course/v1/course.proto'),
      resolve(process.cwd(), '../../proto/course/v1/course.proto'),
      join(__dirname, '../../../../proto/course/v1/course.proto'),
      join(__dirname, '../../../proto/course/v1/course.proto'),
    ].filter((value): value is string => Boolean(value));

    const protoPath = candidates.find((candidate) => existsSync(candidate));
    if (!protoPath) {
      throw new Error(
        `course proto not found; checked: ${candidates.join(', ')}`,
      );
    }

    return protoPath;
  }

  private toCourse(course: ProtoCourse | undefined): Course {
    return {
      id: course?.id ?? '',
      name: course?.name ?? '',
      enrollmentCode: course?.enrollmentCode ?? '',
      professorId: course?.professorId ?? '',
      createdAt: course?.createdAt,
      updatedAt: course?.updatedAt,
    };
  }

  private toGroup(group: ProtoGroup | undefined): Group {
    return {
      id: group?.id ?? '',
      courseId: group?.courseId ?? '',
      name: group?.name ?? '',
      createdAt: group?.createdAt,
      updatedAt: group?.updatedAt,
    };
  }
}
