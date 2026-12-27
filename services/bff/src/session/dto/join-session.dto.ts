import { IsString, MinLength } from 'class-validator';

export class JoinSessionDto {
  @IsString()
  @MinLength(1)
  code!: string;
}
