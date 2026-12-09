export type QuestionType = 'SINGLE_CHOICE' | 'TRUE_FALSE' | 'MULTIPLE_CHOICE';
export type Difficulty = 'EASY' | 'MEDIUM' | 'HARD';

export type CallerIdentity = {
  userId: string;
  role: string;
};

export type AnswerOption = {
  id?: string;
  text: string;
  isCorrect: boolean;
};

export type Question = {
  id: string;
  ownerId: string;
  type: QuestionType;
  text: string;
  options: AnswerOption[];
  difficulty?: Difficulty;
  tags: string[];
  createdAt?: string;
  updatedAt?: string;
};

export type CreateQuestionInput = {
  type: QuestionType;
  text: string;
  options: Array<{ text: string; isCorrect: boolean }>;
  difficulty?: Difficulty;
  tags?: string[];
};

export type QuizSettings = {
  timePerQuestionSeconds: number;
  speedBonusEnabled: boolean;
};

export type QuizQuestion = {
  position: number;
  sourceQuestionId: string;
  type: QuestionType;
  text: string;
  options: AnswerOption[];
  difficulty?: Difficulty;
  tags: string[];
};

export type Quiz = {
  id: string;
  ownerId: string;
  title: string;
  questions: QuizQuestion[];
  settings: QuizSettings;
  createdAt?: string;
  updatedAt?: string;
};

export type CreateQuizInput = {
  title: string;
  questionIds: string[];
  settings?: Partial<QuizSettings>;
};

export type ListQuestionsInput = {
  page?: number;
  pageSize?: number;
  text?: string;
  tag?: string;
  difficulty?: Difficulty;
};

export type QuestionList = {
  questions: Question[];
  total: number;
};

export type QuizList = {
  quizzes: Quiz[];
  total: number;
};

export type ImportQuestionError = {
  position: number;
  errors: string[];
};

export type ImportQuestionsResult = {
  imported: number;
  errors: ImportQuestionError[];
};

export const QUIZ_BANK_CLIENT = Symbol('QUIZ_BANK_CLIENT');

export interface QuizBankClient {
  listQuestions(
    identity: CallerIdentity,
    input?: ListQuestionsInput,
  ): Promise<QuestionList>;

  getQuestion(identity: CallerIdentity, questionId: string): Promise<Question>;

  createQuestion(
    identity: CallerIdentity,
    input: CreateQuestionInput,
  ): Promise<Question>;

  updateQuestion(
    identity: CallerIdentity,
    questionId: string,
    input: CreateQuestionInput,
  ): Promise<Question>;

  deleteQuestion(identity: CallerIdentity, questionId: string): Promise<void>;

  exportQuestions(identity: CallerIdentity): Promise<string>;

  importQuestions(
    identity: CallerIdentity,
    json: string,
  ): Promise<ImportQuestionsResult>;

  listQuizzes(
    identity: CallerIdentity,
    page?: number,
    pageSize?: number,
  ): Promise<QuizList>;

  getQuiz(identity: CallerIdentity, quizId: string): Promise<Quiz>;

  createQuiz(identity: CallerIdentity, input: CreateQuizInput): Promise<Quiz>;

  updateQuizTitle(
    identity: CallerIdentity,
    quizId: string,
    title: string,
  ): Promise<Quiz>;

  addQuestionToQuiz(
    identity: CallerIdentity,
    quizId: string,
    questionId: string,
  ): Promise<Quiz>;

  removeQuestionFromQuiz(
    identity: CallerIdentity,
    quizId: string,
    questionId: string,
  ): Promise<Quiz>;

  reorderQuizQuestions(
    identity: CallerIdentity,
    quizId: string,
    questionIds: string[],
  ): Promise<Quiz>;

  updateQuizSettings(
    identity: CallerIdentity,
    quizId: string,
    settings: QuizSettings,
  ): Promise<Quiz>;

  deleteQuiz(identity: CallerIdentity, quizId: string): Promise<void>;
}
