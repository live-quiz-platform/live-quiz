import { Module } from '@nestjs/common';
import { UsersModule } from '../users/users.module';
import { GrpcSessionClient } from './grpc-session.client';
import { SESSION_CLIENT } from './session.client';
import { SessionController } from './session.controller';
import { SessionLiveBridge } from './session-live.bridge';
import { SessionService } from './session.service';

@Module({
  imports: [UsersModule],
  controllers: [SessionController],
  providers: [
    SessionService,
    SessionLiveBridge,
    {
      provide: SESSION_CLIENT,
      useClass: GrpcSessionClient,
    },
  ],
})
export class SessionModule {}
