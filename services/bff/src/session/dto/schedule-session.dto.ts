import { IsDateString, IsString, MinLength } from 'class-validator';

export class ScheduleSessionDto {
  @IsString()
  @MinLength(1)
  quizId!: string;

  @IsDateString()
  scheduledAt!: string;

  @IsString()
  @MinLength(1)
  courseId!: string;
}
