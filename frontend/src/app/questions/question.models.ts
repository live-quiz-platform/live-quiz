export type QuestionType = 'SINGLE_CHOICE' | 'TRUE_FALSE';
export type QuestionDifficulty = 'EASY' | 'MEDIUM' | 'HARD';

export interface QuestionOption {
  id?: string;
  text: string;
  isCorrect: boolean;
}

export interface Question {
  id: string;
  ownerId: string;
  type: QuestionType;
  text: string;
  options: QuestionOption[];
  difficulty?: QuestionDifficulty;
  tags: string[];
}

export interface QuestionList {
  questions: Question[];
  total: number;
}

export interface CreateQuestionRequest {
  type: QuestionType;
  text: string;
  options: Array<{ text: string; isCorrect: boolean }>;
  difficulty?: QuestionDifficulty;
  tags: string[];
}
