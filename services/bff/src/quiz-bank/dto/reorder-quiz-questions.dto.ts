import { ArrayMinSize, IsArray, IsString } from 'class-validator';

export class ReorderQuizQuestionsDto {
  @IsArray()
  @ArrayMinSize(1)
  @IsString({ each: true })
  questionIds!: string[];
}
