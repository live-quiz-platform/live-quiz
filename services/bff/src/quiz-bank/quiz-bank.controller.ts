import {
  Body,
  Controller,
  Delete,
  Get,
  Headers,
  HttpCode,
  HttpStatus,
  Param,
  Patch,
  Post,
  Put,
  Query,
} from '@nestjs/common';
import { AccessTokenVerifier } from '../users/access-token.verifier';
import { AddQuestionToQuizDto } from './dto/add-question-to-quiz.dto';
import { CreateQuestionDto } from './dto/create-question.dto';
import { CreateQuizDto } from './dto/create-quiz.dto';
import { ImportQuestionsDto } from './dto/import-questions.dto';
import { ListQuestionsQueryDto } from './dto/list-questions-query.dto';
import { ListQuizzesQueryDto } from './dto/list-quizzes-query.dto';
import { ReorderQuizQuestionsDto } from './dto/reorder-quiz-questions.dto';
import { UpdateQuizSettingsDto } from './dto/update-quiz-settings.dto';
import { UpdateQuizTitleDto } from './dto/update-quiz-title.dto';
import { CallerIdentity } from './quiz-bank.client';
import { QuizBankService } from './quiz-bank.service';

@Controller()
export class QuizBankController {
  constructor(
    private readonly quizBankService: QuizBankService,
    private readonly accessTokenVerifier: AccessTokenVerifier,
  ) {}

  @Get('questions')
  listQuestions(
    @Headers('authorization') authorization: string | undefined,
    @Query() query: ListQuestionsQueryDto,
  ) {
    return this.quizBankService.listQuestions(this.identity(authorization), {
      page: query.page,
      pageSize: query.pageSize,
      text: query.text,
      tag: query.tag,
      difficulty: query.difficulty,
    });
  }

  @Get('questions/export')
  async exportQuestions(
    @Headers('authorization') authorization: string | undefined,
  ) {
    const json = await this.quizBankService.exportQuestions(
      this.identity(authorization),
    );
    return { json };
  }

  @Post('questions/import')
  importQuestions(
    @Headers('authorization') authorization: string | undefined,
    @Body() body: ImportQuestionsDto,
  ) {
    return this.quizBankService.importQuestions(
      this.identity(authorization),
      body.json,
    );
  }

  @Get('questions/:id')
  getQuestion(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
  ) {
    return this.quizBankService.getQuestion(this.identity(authorization), id);
  }

  @Post('questions')
  @HttpCode(HttpStatus.CREATED)
  createQuestion(
    @Headers('authorization') authorization: string | undefined,
    @Body() body: CreateQuestionDto,
  ) {
    return this.quizBankService.createQuestion(this.identity(authorization), {
      type: body.type,
      text: body.text,
      options: body.options.map((option) => ({
        text: option.text,
        isCorrect: option.isCorrect,
      })),
      difficulty: body.difficulty,
      tags: body.tags,
    });
  }

  @Put('questions/:id')
  updateQuestion(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
    @Body() body: CreateQuestionDto,
  ) {
    return this.quizBankService.updateQuestion(
      this.identity(authorization),
      id,
      {
        type: body.type,
        text: body.text,
        options: body.options.map((option) => ({
          text: option.text,
          isCorrect: option.isCorrect,
        })),
        difficulty: body.difficulty,
        tags: body.tags,
      },
    );
  }

  @Delete('questions/:id')
  @HttpCode(HttpStatus.NO_CONTENT)
  async deleteQuestion(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
  ) {
    await this.quizBankService.deleteQuestion(
      this.identity(authorization),
      id,
    );
  }

  @Get('quizzes')
  listQuizzes(
    @Headers('authorization') authorization: string | undefined,
    @Query() query: ListQuizzesQueryDto,
  ) {
    return this.quizBankService.listQuizzes(
      this.identity(authorization),
      query.page,
      query.pageSize,
    );
  }

  @Get('quizzes/:id')
  getQuiz(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
  ) {
    return this.quizBankService.getQuiz(this.identity(authorization), id);
  }

  @Post('quizzes')
  @HttpCode(HttpStatus.CREATED)
  createQuiz(
    @Headers('authorization') authorization: string | undefined,
    @Body() body: CreateQuizDto,
  ) {
    return this.quizBankService.createQuiz(this.identity(authorization), {
      title: body.title,
      questionIds: body.questionIds,
      settings: body.settings
        ? {
            timePerQuestionSeconds: body.settings.timePerQuestionSeconds,
            speedBonusEnabled: body.settings.speedBonusEnabled,
          }
        : undefined,
    });
  }

  @Patch('quizzes/:id')
  updateQuizTitle(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
    @Body() body: UpdateQuizTitleDto,
  ) {
    return this.quizBankService.updateQuizTitle(
      this.identity(authorization),
      id,
      body.title,
    );
  }

  @Post('quizzes/:id/questions')
  addQuestionToQuiz(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
    @Body() body: AddQuestionToQuizDto,
  ) {
    return this.quizBankService.addQuestionToQuiz(
      this.identity(authorization),
      id,
      body.questionId,
    );
  }

  @Delete('quizzes/:id/questions/:questionId')
  @HttpCode(HttpStatus.NO_CONTENT)
  async removeQuestionFromQuiz(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
    @Param('questionId') questionId: string,
  ) {
    await this.quizBankService.removeQuestionFromQuiz(
      this.identity(authorization),
      id,
      questionId,
    );
  }

  @Put('quizzes/:id/questions/order')
  reorderQuizQuestions(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
    @Body() body: ReorderQuizQuestionsDto,
  ) {
    return this.quizBankService.reorderQuizQuestions(
      this.identity(authorization),
      id,
      body.questionIds,
    );
  }

  @Patch('quizzes/:id/settings')
  updateQuizSettings(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
    @Body() body: UpdateQuizSettingsDto,
  ) {
    return this.quizBankService.updateQuizSettings(
      this.identity(authorization),
      id,
      {
        timePerQuestionSeconds: body.timePerQuestionSeconds,
        speedBonusEnabled: body.speedBonusEnabled,
      },
    );
  }

  @Delete('quizzes/:id')
  @HttpCode(HttpStatus.NO_CONTENT)
  async deleteQuiz(
    @Headers('authorization') authorization: string | undefined,
    @Param('id') id: string,
  ) {
    await this.quizBankService.deleteQuiz(this.identity(authorization), id);
  }

  private identity(authorization?: string): CallerIdentity {
    return this.accessTokenVerifier.verifyAuthorizationHeader(authorization);
  }
}
