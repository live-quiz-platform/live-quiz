import { IsString, MinLength } from 'class-validator';

export class ImportQuestionsDto {
  @IsString()
  @MinLength(2)
  json!: string;
}
