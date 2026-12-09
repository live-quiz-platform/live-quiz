import { IsString, MinLength } from 'class-validator';

export class UpdateQuizTitleDto {
  @IsString()
  @MinLength(1)
  title!: string;
}
