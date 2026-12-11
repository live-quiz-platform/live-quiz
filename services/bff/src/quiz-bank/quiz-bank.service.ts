import { Inject, Injectable } from '@nestjs/common';
import {
  CallerIdentity,
  CreateQuestionInput,
  CreateQuizInput,
  ListQuestionsInput,
  QUIZ_BANK_CLIENT,
  QuizBankClient,
  QuizSettings,
} from './quiz-bank.client';

@Injectable()
export class QuizBankService {
  constructor(
    @Inject(QUIZ_BANK_CLIENT) private readonly quizBankClient: QuizBankClient,
  ) {}

  listQuestions(identity: CallerIdentity, input?: ListQuestionsInput) {
    return this.quizBankClient.listQuestions(identity, input);
  }

  getQuestion(identity: CallerIdentity, questionId: string) {
    return this.quizBankClient.getQuestion(identity, questionId);
  }

  createQuestion(identity: CallerIdentity, input: CreateQuestionInput) {
    return this.quizBankClient.createQuestion(identity, input);
  }

  updateQuestion(
    identity: CallerIdentity,
    questionId: string,
    input: CreateQuestionInput,
  ) {
    return this.quizBankClient.updateQuestion(identity, questionId, input);
  }

  deleteQuestion(identity: CallerIdentity, questionId: string) {
    return this.quizBankClient.deleteQuestion(identity, questionId);
  }

  exportQuestions(identity: CallerIdentity) {
    return this.quizBankClient.exportQuestions(identity);
  }

  importQuestions(identity: CallerIdentity, json: string) {
    return this.quizBankClient.importQuestions(identity, json);
  }

  listQuizzes(identity: CallerIdentity, page?: number, pageSize?: number) {
    return this.quizBankClient.listQuizzes(identity, page, pageSize);
  }

  getQuiz(identity: CallerIdentity, quizId: string) {
    return this.quizBankClient.getQuiz(identity, quizId);
  }

  createQuiz(identity: CallerIdentity, input: CreateQuizInput) {
    return this.quizBankClient.createQuiz(identity, input);
  }

  updateQuizTitle(identity: CallerIdentity, quizId: string, title: string) {
    return this.quizBankClient.updateQuizTitle(identity, quizId, title);
  }

  addQuestionToQuiz(
    identity: CallerIdentity,
    quizId: string,
    questionId: string,
  ) {
    return this.quizBankClient.addQuestionToQuiz(identity, quizId, questionId);
  }

  removeQuestionFromQuiz(
    identity: CallerIdentity,
    quizId: string,
    questionId: string,
  ) {
    return this.quizBankClient.removeQuestionFromQuiz(
      identity,
      quizId,
      questionId,
    );
  }

  reorderQuizQuestions(
    identity: CallerIdentity,
    quizId: string,
    questionIds: string[],
  ) {
    return this.quizBankClient.reorderQuizQuestions(
      identity,
      quizId,
      questionIds,
    );
  }

  updateQuizSettings(
    identity: CallerIdentity,
    quizId: string,
    settings: QuizSettings,
  ) {
    return this.quizBankClient.updateQuizSettings(identity, quizId, settings);
  }

  deleteQuiz(identity: CallerIdentity, quizId: string) {
    return this.quizBankClient.deleteQuiz(identity, quizId);
  }
}
