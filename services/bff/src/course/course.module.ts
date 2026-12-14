import { Module } from '@nestjs/common';
import { UsersModule } from '../users/users.module';
import { COURSE_CLIENT } from './course.client';
import { CourseController } from './course.controller';
import { CourseService } from './course.service';
import { GrpcCourseClient } from './grpc-course.client';

@Module({
  imports: [UsersModule],
  controllers: [CourseController],
  providers: [
    CourseService,
    {
      provide: COURSE_CLIENT,
      useClass: GrpcCourseClient,
    },
  ],
})
export class CourseModule {}
