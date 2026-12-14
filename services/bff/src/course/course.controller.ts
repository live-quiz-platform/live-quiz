import {
  Body,
  Controller,
  Get,
  Headers,
  HttpCode,
  HttpStatus,
  Param,
  Post,
  Query,
} from '@nestjs/common';
import { AccessTokenVerifier } from '../users/access-token.verifier';
import { CallerIdentity } from './course.client';
import { CourseService } from './course.service';
import { CreateCourseDto } from './dto/create-course.dto';
import { CreateGroupDto } from './dto/create-group.dto';
import { ListCoursesQueryDto } from './dto/list-courses-query.dto';
import { ListGroupsQueryDto } from './dto/list-groups-query.dto';

@Controller()
export class CourseController {
  constructor(
    private readonly courseService: CourseService,
    private readonly accessTokenVerifier: AccessTokenVerifier,
  ) {}

  @Get('courses')
  listCourses(
    @Headers('authorization') authorization: string | undefined,
    @Query() query: ListCoursesQueryDto,
  ) {
    return this.courseService.listCourses(this.identity(authorization), {
      page: query.page,
      pageSize: query.pageSize,
      professorId: query.professorId,
    });
  }

  @Post('courses')
  @HttpCode(HttpStatus.CREATED)
  createCourse(
    @Headers('authorization') authorization: string | undefined,
    @Body() body: CreateCourseDto,
  ) {
    return this.courseService.createCourse(this.identity(authorization), {
      name: body.name,
      professorId: body.professorId,
    });
  }

  @Get('courses/:id')
  getCourse(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
  ) {
    return this.courseService.getCourse(this.identity(authorization), id);
  }

  @Get('courses/:id/groups')
  listCourseGroups(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
    @Query() query: ListGroupsQueryDto,
  ) {
    return this.courseService.listCourseGroups(
      this.identity(authorization),
      id,
      {
        page: query.page,
        pageSize: query.pageSize,
      },
    );
  }

  @Post('courses/:id/groups')
  @HttpCode(HttpStatus.CREATED)
  createGroup(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
    @Body() body: CreateGroupDto,
  ) {
    return this.courseService.createGroup(
      this.identity(authorization),
      id,
      body.name,
    );
  }

  private identity(authorization?: string): CallerIdentity {
    return this.accessTokenVerifier.verifyAuthorizationHeader(authorization);
  }
}
