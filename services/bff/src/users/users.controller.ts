import {
  Body,
  Controller,
  Get,
  Headers,
  HttpCode,
  HttpStatus,
  Param,
  Patch,
  Post,
} from '@nestjs/common';
import { LoginDto } from './dto/login.dto';
import { LogoutDto } from './dto/logout.dto';
import { RefreshTokenDto } from './dto/refresh-token.dto';
import { RegisterDto } from './dto/register.dto';
import { SetAccountStatusDto } from './dto/set-account-status.dto';
import { SetUserRoleDto } from './dto/set-user-role.dto';
import { UsersService } from './users.service';

@Controller()
export class UsersController {
  constructor(private readonly usersService: UsersService) {}

  @Post('auth/register')
  @HttpCode(HttpStatus.CREATED)
  register(@Body() dto: RegisterDto) {
    return this.usersService.register(dto);
  }

  @Post('auth/login')
  @HttpCode(HttpStatus.OK)
  login(@Body() dto: LoginDto) {
    return this.usersService.login(dto);
  }

  @Post('auth/refresh')
  @HttpCode(HttpStatus.OK)
  refresh(@Body() dto: RefreshTokenDto) {
    return this.usersService.refresh(dto);
  }

  @Post('auth/logout')
  @HttpCode(HttpStatus.OK)
  logout(@Body() dto: LogoutDto) {
    return this.usersService.logout(dto);
  }

  @Get('me')
  me(@Headers('authorization') authorization?: string) {
    return this.usersService.me(authorization);
  }

  @Patch('admin/users/:userId/status')
  setAccountStatus(
    @Headers('authorization') authorization: string | undefined,
    @Param('userId') userId: string,
    @Body() dto: SetAccountStatusDto,
  ) {
    return this.usersService.setAccountStatus(authorization, userId, dto);
  }

  @Patch('admin/users/:userId/role')
  setUserRole(
    @Headers('authorization') authorization: string | undefined,
    @Param('userId') userId: string,
    @Body() dto: SetUserRoleDto,
  ) {
    return this.usersService.setUserRole(authorization, userId, dto);
  }
}
