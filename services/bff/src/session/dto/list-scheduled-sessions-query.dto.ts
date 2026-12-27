import { IsOptional, IsString } from 'class-validator';

export class ListScheduledSessionsQueryDto {
  @IsOptional()
  @IsString()
  courseId?: string;
}
