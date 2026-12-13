import { IsIn, IsString } from 'class-validator';

export class SetUserRoleDto {
  @IsString()
  @IsIn(['student', 'professor', 'administrator'])
  role!: 'student' | 'professor' | 'administrator';
}
