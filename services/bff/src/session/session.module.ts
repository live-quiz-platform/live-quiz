import { Module } from '@nestjs/common';
import { UsersModule } from '../users/users.module';
import { GrpcSessionClient } from './grpc-session.client';
import { SESSION_CLIENT } from './session.client';
import { SessionController } from './session.controller';
import { SessionService } from './session.service';

@Module({
  imports: [UsersModule],
  controllers: [SessionController],
  providers: [
    SessionService,
    {
      provide: SESSION_CLIENT,
      useClass: GrpcSessionClient,
    },
  ],
})
export class SessionModule {}
