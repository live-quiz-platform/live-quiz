import { existsSync } from 'fs';
import { join, resolve } from 'path';
import { Injectable, Logger, OnModuleDestroy } from '@nestjs/common';
import { ConfigService } from '@nestjs/config';
import * as grpc from '@grpc/grpc-js';
import * as protoLoader from '@grpc/proto-loader';
import {
  AnswerOption,
  CallerIdentity,
  CreateQuestionInput,
  CreateQuizInput,
  Difficulty,
  ImportQuestionsResult,
  ListQuestionsInput,
  Question,
  QuestionList,
  QuestionType,
  Quiz,
  QuizBankClient,
  QuizList,
  QuizQuestion,
  QuizSettings,
} from './quiz-bank.client';
import { mapQuizBankGrpcError } from './quiz-bank-grpc-error.mapper';

type GrpcUnary<TReq, TRes> = (
  request: TReq,
  metadata: grpc.Metadata,
  callback: (error: grpc.ServiceError | null, response: TRes) => void,
) => void;

type QuestionServiceClient = {
  listQuestions: GrpcUnary<
    Record<string, unknown>,
    { questions: ProtoQuestion[]; total: number }
  >;
  getQuestion: GrpcUnary<{ id: string }, { question: ProtoQuestion }>;
  createQuestion: GrpcUnary<
    Record<string, unknown>,
    { question: ProtoQuestion }
  >;
  updateQuestion: GrpcUnary<
    Record<string, unknown>,
    { question: ProtoQuestion }
  >;
  deleteQuestion: GrpcUnary<{ id: string }, Record<string, never>>;
  exportQuestions: GrpcUnary<Record<string, never>, { json?: string }>;
  importQuestions: GrpcUnary<
    { json: string },
    {
      imported?: number;
      errors?: Array<{ position?: number; errors?: string[] }>;
    }
  >;
  close: () => void;
};
type QuizServiceClient = {
  listQuizzes: GrpcUnary<
    { page?: number; pageSize?: number },
    { quizzes: ProtoQuiz[]; total: number }
  >;
  getQuiz: GrpcUnary<{ id: string }, { quiz: ProtoQuiz }>;
  createQuiz: GrpcUnary<Record<string, unknown>, { quiz: ProtoQuiz }>;
  updateQuizTitle: GrpcUnary<
    { id: string; title: string },
    { quiz: ProtoQuiz }
  >;
  addQuestionToQuiz: GrpcUnary<
    { quizId: string; questionId: string },
    { quiz: ProtoQuiz }
  >;
  removeQuestionFromQuiz: GrpcUnary<
    { quizId: string; questionId: string },
    { quiz: ProtoQuiz }
  >;
  reorderQuizQuestions: GrpcUnary<
    { quizId: string; questionIds: string[] },
    { quiz: ProtoQuiz }
  >;
  updateQuizSettings: GrpcUnary<
    { quizId: string; settings: Record<string, unknown> },
    { quiz: ProtoQuiz }
  >;
  deleteQuiz: GrpcUnary<{ id: string }, Record<string, never>>;
  close: () => void;
};

type ProtoOption = {
  id?: string;
  text?: string;
  isCorrect?: boolean;
};

type ProtoQuestion = {
  id?: string;
  ownerId?: string;
  type?: string | number;
  text?: string;
  options?: ProtoOption[];
  difficulty?: string | number;
  tags?: string[];
  createdAt?: string;
  updatedAt?: string;
};

type ProtoQuizQuestion = {
  position?: number;
  sourceQuestionId?: string;
  type?: string | number;
  text?: string;
  options?: ProtoOption[];
  difficulty?: string | number;
  tags?: string[];
};

type ProtoQuiz = {
  id?: string;
  ownerId?: string;
  title?: string;
  questions?: ProtoQuizQuestion[];
  settings?: {
    timePerQuestionSeconds?: number;
    speedBonusEnabled?: boolean;
  };
  createdAt?: string;
  updatedAt?: string;
};

@Injectable()
export class GrpcQuizBankClient implements QuizBankClient, OnModuleDestroy {
  private readonly logger = new Logger(GrpcQuizBankClient.name);
  private questionClient?: QuestionServiceClient;
  private quizClient?: QuizServiceClient;

  constructor(private readonly config: ConfigService) {}

  listQuestions(
    identity: CallerIdentity,
    input: ListQuestionsInput = {},
  ): Promise<QuestionList> {
    const client = this.getQuestionClient();
    const request: Record<string, unknown> = {
      page: input.page ?? 1,
      pageSize: input.pageSize ?? 20,
    };
    if (input.text) {
      request.text = input.text;
    }
    if (input.tag) {
      request.tag = input.tag;
    }
    if (input.difficulty) {
      request.difficulty = this.toProtoDifficulty(input.difficulty);
    }

    return this.call(() =>
      this.unary(client, client.listQuestions, identity, request),
    ).then((response) => ({
      questions: (response.questions ?? []).map((question) =>
        this.toQuestion(question),
      ),
      total: Number(response.total ?? 0),
    }));
  }

  getQuestion(identity: CallerIdentity, questionId: string): Promise<Question> {
    const client = this.getQuestionClient();
    return this.call(() =>
      this.unary(client, client.getQuestion, identity, { id: questionId }),
    ).then((response) => this.toQuestion(response.question));
  }

  createQuestion(
    identity: CallerIdentity,
    input: CreateQuestionInput,
  ): Promise<Question> {
    const client = this.getQuestionClient();
    return this.call(() =>
      this.unary(client, client.createQuestion, identity, {
        type: this.toProtoQuestionType(input.type),
        text: input.text,
        options: input.options.map((option) => ({
          text: option.text,
          isCorrect: option.isCorrect,
        })),
        difficulty: input.difficulty
          ? this.toProtoDifficulty(input.difficulty)
          : 'DIFFICULTY_UNSPECIFIED',
        tags: input.tags ?? [],
      }),
    ).then((response) => this.toQuestion(response.question));
  }

  updateQuestion(
    identity: CallerIdentity,
    questionId: string,
    input: CreateQuestionInput,
  ): Promise<Question> {
    const client = this.getQuestionClient();
    return this.call(() =>
      this.unary(client, client.updateQuestion, identity, {
        id: questionId,
        type: this.toProtoQuestionType(input.type),
        text: input.text,
        options: input.options.map((option) => ({
          text: option.text,
          isCorrect: option.isCorrect,
        })),
        difficulty: input.difficulty
          ? this.toProtoDifficulty(input.difficulty)
          : 'DIFFICULTY_UNSPECIFIED',
        tags: input.tags ?? [],
      }),
    ).then((response) => this.toQuestion(response.question));
  }

  deleteQuestion(identity: CallerIdentity, questionId: string): Promise<void> {
    const client = this.getQuestionClient();
    return this.call(() =>
      this.unary(client, client.deleteQuestion, identity, { id: questionId }),
    ).then(() => undefined);
  }

  exportQuestions(identity: CallerIdentity): Promise<string> {
    const client = this.getQuestionClient();
    return this.call(() =>
      this.unary(client, client.exportQuestions, identity, {}),
    ).then((response) => response.json ?? '[]');
  }

  importQuestions(
    identity: CallerIdentity,
    json: string,
  ): Promise<ImportQuestionsResult> {
    const client = this.getQuestionClient();
    return this.call(() =>
      this.unary(client, client.importQuestions, identity, { json }),
    ).then((response) => ({
      imported: Number(response.imported ?? 0),
      errors: (response.errors ?? []).map((error) => ({
        position: Number(error.position ?? 0),
        errors: error.errors ?? [],
      })),
    }));
  }

  listQuizzes(
    identity: CallerIdentity,
    page = 1,
    pageSize = 20,
  ): Promise<QuizList> {
    const client = this.getQuizClient();
    return this.call(() =>
      this.unary(client, client.listQuizzes, identity, { page, pageSize }),
    ).then((response) => ({
      quizzes: (response.quizzes ?? []).map((quiz) => this.toQuiz(quiz)),
      total: Number(response.total ?? 0),
    }));
  }

  getQuiz(identity: CallerIdentity, quizId: string): Promise<Quiz> {
    const client = this.getQuizClient();
    return this.call(() =>
      this.unary(client, client.getQuiz, identity, { id: quizId }),
    ).then((response) => this.toQuiz(response.quiz));
  }

  createQuiz(identity: CallerIdentity, input: CreateQuizInput): Promise<Quiz> {
    const request: Record<string, unknown> = {
      title: input.title,
      questionIds: input.questionIds,
    };

    if (input.settings) {
      request.settings = {
        timePerQuestionSeconds: input.settings.timePerQuestionSeconds ?? 30,
        speedBonusEnabled: input.settings.speedBonusEnabled ?? false,
      };
    }

    const client = this.getQuizClient();
    return this.call(() =>
      this.unary(client, client.createQuiz, identity, request),
    ).then((response) => this.toQuiz(response.quiz));
  }

  updateQuizTitle(
    identity: CallerIdentity,
    quizId: string,
    title: string,
  ): Promise<Quiz> {
    const client = this.getQuizClient();
    return this.call(() =>
      this.unary(client, client.updateQuizTitle, identity, {
        id: quizId,
        title,
      }),
    ).then((response) => this.toQuiz(response.quiz));
  }

  addQuestionToQuiz(
    identity: CallerIdentity,
    quizId: string,
    questionId: string,
  ): Promise<Quiz> {
    const client = this.getQuizClient();
    return this.call(() =>
      this.unary(client, client.addQuestionToQuiz, identity, {
        quizId,
        questionId,
      }),
    ).then((response) => this.toQuiz(response.quiz));
  }

  removeQuestionFromQuiz(
    identity: CallerIdentity,
    quizId: string,
    questionId: string,
  ): Promise<Quiz> {
    const client = this.getQuizClient();
    return this.call(() =>
      this.unary(client, client.removeQuestionFromQuiz, identity, {
        quizId,
        questionId,
      }),
    ).then((response) => this.toQuiz(response.quiz));
  }

  reorderQuizQuestions(
    identity: CallerIdentity,
    quizId: string,
    questionIds: string[],
  ): Promise<Quiz> {
    const client = this.getQuizClient();
    return this.call(() =>
      this.unary(client, client.reorderQuizQuestions, identity, {
        quizId,
        questionIds,
      }),
    ).then((response) => this.toQuiz(response.quiz));
  }

  updateQuizSettings(
    identity: CallerIdentity,
    quizId: string,
    settings: QuizSettings,
  ): Promise<Quiz> {
    const client = this.getQuizClient();
    return this.call(() =>
      this.unary(client, client.updateQuizSettings, identity, {
        quizId,
        settings: {
          timePerQuestionSeconds: settings.timePerQuestionSeconds,
          speedBonusEnabled: settings.speedBonusEnabled,
        },
      }),
    ).then((response) => this.toQuiz(response.quiz));
  }

  deleteQuiz(identity: CallerIdentity, quizId: string): Promise<void> {
    const client = this.getQuizClient();
    return this.call(() =>
      this.unary(client, client.deleteQuiz, identity, { id: quizId }),
    ).then(() => undefined);
  }

  onModuleDestroy() {
    this.questionClient?.close();
    this.quizClient?.close();
  }

  private async call<T>(action: () => Promise<T>): Promise<T> {
    try {
      return await action();
    } catch (error) {
      mapQuizBankGrpcError(error);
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
    metadata.set('x-user-role', this.toQuizBankRole(identity.role));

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

  private getQuestionClient(): QuestionServiceClient {
    this.ensureClients();
    return this.questionClient!;
  }

  private getQuizClient(): QuizServiceClient {
    this.ensureClients();
    return this.quizClient!;
  }

  private ensureClients() {
    if (this.questionClient && this.quizClient) {
      return;
    }

    const url = this.config.getOrThrow<string>('QUIZ_BANK_GRPC_URL');
    const protoRoot = this.resolveProtoRoot();
    const loaderOptions: protoLoader.Options = {
      keepCase: false,
      longs: String,
      enums: String,
      defaults: true,
      oneofs: true,
      includeDirs: [protoRoot],
    };

    const questionPackage = grpc.loadPackageDefinition(
      protoLoader.loadSync(
        join(protoRoot, 'question_bank/v1/question_bank.proto'),
        loaderOptions,
      ),
    ) as unknown as {
      question_bank: {
        v1: {
          QuestionService: new (
            address: string,
            credentials: grpc.ChannelCredentials,
          ) => QuestionServiceClient;
        };
      };
    };

    const quizPackage = grpc.loadPackageDefinition(
      protoLoader.loadSync(join(protoRoot, 'quiz/v1/quiz.proto'), loaderOptions),
    ) as unknown as {
      quiz: {
        v1: {
          QuizService: new (
            address: string,
            credentials: grpc.ChannelCredentials,
          ) => QuizServiceClient;
        };
      };
    };

    const credentials = grpc.credentials.createInsecure();
    this.questionClient = new questionPackage.question_bank.v1.QuestionService(
      url,
      credentials,
    );
    this.quizClient = new quizPackage.quiz.v1.QuizService(url, credentials);
    this.logger.log(`Quiz-bank gRPC clients ready (${url})`);
  }

  private resolveProtoRoot(): string {
    const configured = this.config.get<string>('QUIZ_BANK_PROTO_ROOT');
    const candidates = [
      configured ? resolve(process.cwd(), configured) : undefined,
      resolve(process.cwd(), 'proto'),
      resolve(process.cwd(), '../../proto'),
      join(__dirname, '../../../../proto'),
      join(__dirname, '../../../proto'),
    ].filter((value): value is string => Boolean(value));

    const protoRoot = candidates.find((candidate) =>
      existsSync(join(candidate, 'question_bank/v1/question_bank.proto')),
    );

    if (!protoRoot) {
      throw new Error(
        `quiz-bank proto root not found; checked: ${candidates.join(', ')}`,
      );
    }

    return protoRoot;
  }

  private toQuizBankRole(role: string): string {
    const normalized = role.trim().toUpperCase();
    if (normalized === 'PROFESSOR' || normalized === 'TEACHER') {
      return 'TEACHER';
    }
    return normalized;
  }

  private toProtoQuestionType(type: QuestionType): string {
    return `QUESTION_TYPE_${type}`;
  }

  private toProtoDifficulty(difficulty: Difficulty): string {
    return `DIFFICULTY_${difficulty}`;
  }

  private fromProtoQuestionType(value: string | number | undefined): QuestionType {
    const normalized = String(value ?? '')
      .replace(/^QUESTION_TYPE_/, '')
      .toUpperCase();
    if (normalized === 'TRUE_FALSE') {
      return 'TRUE_FALSE';
    }
    if (normalized === 'MULTIPLE_CHOICE') {
      return 'MULTIPLE_CHOICE';
    }
    return 'SINGLE_CHOICE';
  }

  private fromProtoDifficulty(
    value: string | number | undefined,
  ): Difficulty | undefined {
    const normalized = String(value ?? '')
      .replace(/^DIFFICULTY_/, '')
      .toUpperCase();
    if (
      normalized === 'EASY' ||
      normalized === 'MEDIUM' ||
      normalized === 'HARD'
    ) {
      return normalized;
    }
    return undefined;
  }

  private toOption(option: ProtoOption): AnswerOption {
    return {
      id: option.id,
      text: option.text ?? '',
      isCorrect: Boolean(option.isCorrect),
    };
  }

  private toQuestion(question: ProtoQuestion): Question {
    return {
      id: question.id ?? '',
      ownerId: question.ownerId ?? '',
      type: this.fromProtoQuestionType(question.type),
      text: question.text ?? '',
      options: (question.options ?? []).map((option) => this.toOption(option)),
      difficulty: this.fromProtoDifficulty(question.difficulty),
      tags: question.tags ?? [],
      createdAt: question.createdAt,
      updatedAt: question.updatedAt,
    };
  }

  private toQuizQuestion(question: ProtoQuizQuestion): QuizQuestion {
    return {
      position: Number(question.position ?? 0),
      sourceQuestionId: question.sourceQuestionId ?? '',
      type: this.fromProtoQuestionType(question.type),
      text: question.text ?? '',
      options: (question.options ?? []).map((option) => this.toOption(option)),
      difficulty: this.fromProtoDifficulty(question.difficulty),
      tags: question.tags ?? [],
    };
  }

  private toQuiz(quiz: ProtoQuiz): Quiz {
    const settings: QuizSettings = {
      timePerQuestionSeconds: Number(
        quiz.settings?.timePerQuestionSeconds ?? 30,
      ),
      speedBonusEnabled: Boolean(quiz.settings?.speedBonusEnabled),
    };

    return {
      id: quiz.id ?? '',
      ownerId: quiz.ownerId ?? '',
      title: quiz.title ?? '',
      questions: (quiz.questions ?? []).map((question) =>
        this.toQuizQuestion(question),
      ),
      settings,
      createdAt: quiz.createdAt,
      updatedAt: quiz.updatedAt,
    };
  }
}
