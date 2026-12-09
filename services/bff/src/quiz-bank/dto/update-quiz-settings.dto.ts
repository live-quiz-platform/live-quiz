import { IsBoolean, IsInt, Min } from 'class-validator';

export class UpdateQuizSettingsDto {
  @IsInt()
  @Min(1)
  timePerQuestionSeconds!: number;

  @IsBoolean()
  speedBonusEnabled!: boolean;
}
