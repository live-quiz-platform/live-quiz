import { IsString, MinLength } from 'class-validator';

export class AddQuestionToQuizDto {
  @IsString()
  @MinLength(1)
  questionId!: string;
}
