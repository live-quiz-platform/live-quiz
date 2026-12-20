import { ArrayMinSize, IsArray, IsString } from 'class-validator';

export class SubmitAnswerDto {
  @IsArray()
  @ArrayMinSize(1)
  @IsString({ each: true })
  optionIds!: string[];
}
