import {
  BadRequestException,
  ConflictException,
  ForbiddenException,
  NotFoundException,
  PreconditionFailedException,
  UnauthorizedException,
} from '@nestjs/common';
import { status as GrpcStatus } from '@grpc/grpc-js';
import { mapCourseGrpcError } from './course-grpc-error.mapper';

describe('mapCourseGrpcError', () => {
  it('maps INVALID_ARGUMENT to 400', () => {
    expect(() =>
      mapCourseGrpcError({
        code: GrpcStatus.INVALID_ARGUMENT,
        details: 'name: invalid',
      }),
    ).toThrow(BadRequestException);
  });

  it('maps NOT_FOUND to 404', () => {
    expect(() =>
      mapCourseGrpcError({
        code: GrpcStatus.NOT_FOUND,
        details: 'cursul nu exista',
      }),
    ).toThrow(NotFoundException);
  });

  it('maps ALREADY_EXISTS to 409', () => {
    expect(() =>
      mapCourseGrpcError({
        code: GrpcStatus.ALREADY_EXISTS,
        details: 'numele cursului exista deja',
      }),
    ).toThrow(ConflictException);
  });

  it('maps ABORTED to 409', () => {
    expect(() =>
      mapCourseGrpcError({
        code: GrpcStatus.ABORTED,
        details: 'conflict la generarea codului de inscriere',
      }),
    ).toThrow(ConflictException);
  });

  it('maps FAILED_PRECONDITION to 412', () => {
    expect(() =>
      mapCourseGrpcError({
        code: GrpcStatus.FAILED_PRECONDITION,
        details: 'profesorul asignat este inactiv sau nu are rolul professor',
      }),
    ).toThrow(PreconditionFailedException);
  });

  it('maps UNAUTHENTICATED to 401', () => {
    expect(() =>
      mapCourseGrpcError({
        code: GrpcStatus.UNAUTHENTICATED,
        details: 'lipsesc x-user-id sau x-user-role',
      }),
    ).toThrow(UnauthorizedException);
  });

  it('maps PERMISSION_DENIED to 403', () => {
    expect(() =>
      mapCourseGrpcError({
        code: GrpcStatus.PERMISSION_DENIED,
        details: 'acces permis doar administratorilor',
      }),
    ).toThrow(ForbiddenException);
  });
});
