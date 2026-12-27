import {
  BadRequestException,
  ForbiddenException,
  NotFoundException,
  PreconditionFailedException,
  ServiceUnavailableException,
  UnauthorizedException,
} from '@nestjs/common';
import { status as GrpcStatus } from '@grpc/grpc-js';
import { mapSessionGrpcError } from './session-grpc-error.mapper';

describe('mapSessionGrpcError', () => {
  it('maps INVALID_ARGUMENT to 400', () => {
    expect(() =>
      mapSessionGrpcError({
        code: GrpcStatus.INVALID_ARGUMENT,
        details: 'quiz_id: invalid',
      }),
    ).toThrow(BadRequestException);
  });

  it('maps NOT_FOUND to 404', () => {
    expect(() =>
      mapSessionGrpcError({
        code: GrpcStatus.NOT_FOUND,
        details: 'session not found',
      }),
    ).toThrow(NotFoundException);
  });

  it('maps FAILED_PRECONDITION to 412', () => {
    expect(() =>
      mapSessionGrpcError({
        code: GrpcStatus.FAILED_PRECONDITION,
        details: 'quiz has no questions',
      }),
    ).toThrow(PreconditionFailedException);
  });

  it('maps UNAUTHENTICATED to 401', () => {
    expect(() =>
      mapSessionGrpcError({
        code: GrpcStatus.UNAUTHENTICATED,
        details: 'lipsesc x-user-id sau x-user-role',
      }),
    ).toThrow(UnauthorizedException);
  });

  it('maps PERMISSION_DENIED to 403', () => {
    expect(() =>
      mapSessionGrpcError({
        code: GrpcStatus.PERMISSION_DENIED,
        details: 'permission denied',
      }),
    ).toThrow(ForbiddenException);
  });

  it('maps UNAVAILABLE to 503', () => {
    expect(() =>
      mapSessionGrpcError({
        code: GrpcStatus.UNAVAILABLE,
        details: 'connection refused',
      }),
    ).toThrow(ServiceUnavailableException);
  });
});
