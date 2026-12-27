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
import { CreateSessionDto } from './dto/create-session.dto';
import { JoinSessionDto } from './dto/join-session.dto';
import { ListScheduledSessionsQueryDto } from './dto/list-scheduled-sessions-query.dto';
import { ScheduleSessionDto } from './dto/schedule-session.dto';
import { SubmitAnswerDto } from './dto/submit-answer.dto';
import { CallerIdentity } from './session.client';
import { SessionService } from './session.service';

@Controller()
export class SessionController {
  constructor(
    private readonly sessionService: SessionService,
    private readonly accessTokenVerifier: AccessTokenVerifier,
  ) {}

  @Post('sessions')
  @HttpCode(HttpStatus.CREATED)
  createSession(
    @Headers('authorization') authorization: string | undefined,
    @Body() body: CreateSessionDto,
  ) {
    return this.sessionService.createSession(
      this.identity(authorization),
      body.quizId,
    );
  }

  @Post('sessions/join')
  @HttpCode(HttpStatus.OK)
  joinSession(
    @Headers('authorization') authorization: string | undefined,
    @Body() body: JoinSessionDto,
  ) {
    return this.sessionService.joinSession(
      this.identity(authorization),
      body.code,
    );
  }

  @Post('sessions/scheduled')
  @HttpCode(HttpStatus.CREATED)
  scheduleSession(
    @Headers('authorization') authorization: string | undefined,
    @Body() body: ScheduleSessionDto,
  ) {
    return this.sessionService.scheduleSession(this.identity(authorization), {
      quizId: body.quizId,
      scheduledAt: body.scheduledAt,
      courseId: body.courseId,
    });
  }

  @Get('sessions/scheduled')
  listScheduledSessions(
    @Headers('authorization') authorization: string | undefined,
    @Query() query: ListScheduledSessionsQueryDto,
  ) {
    return this.sessionService.listScheduledSessions(
      this.identity(authorization),
      query.courseId,
    );
  }

  @Get('sessions/:id')
  getSession(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
  ) {
    return this.sessionService.getSession(this.identity(authorization), id);
  }

  @Post('sessions/:id/open-lobby')
  @HttpCode(HttpStatus.OK)
  openLobby(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
  ) {
    return this.sessionService.openLobby(this.identity(authorization), id);
  }

  @Post('sessions/:id/start')
  @HttpCode(HttpStatus.OK)
  startSession(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
  ) {
    return this.sessionService.startSession(this.identity(authorization), id);
  }

  @Post('sessions/:id/close-question')
  @HttpCode(HttpStatus.OK)
  closeQuestion(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
  ) {
    return this.sessionService.closeQuestion(this.identity(authorization), id);
  }

  @Post('sessions/:id/next')
  @HttpCode(HttpStatus.OK)
  nextQuestion(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
  ) {
    return this.sessionService.nextQuestion(this.identity(authorization), id);
  }

  @Post('sessions/:id/finish')
  @HttpCode(HttpStatus.OK)
  finishSession(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
  ) {
    return this.sessionService.finishSession(this.identity(authorization), id);
  }

  @Post('sessions/:id/answers')
  @HttpCode(HttpStatus.OK)
  submitAnswer(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
    @Body() body: SubmitAnswerDto,
  ) {
    return this.sessionService.submitAnswer(
      this.identity(authorization),
      id,
      body.optionIds,
    );
  }

  private identity(authorization?: string): CallerIdentity {
    return this.accessTokenVerifier.verifyAuthorizationHeader(authorization);
  }
}
