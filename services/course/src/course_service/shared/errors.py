from enum import Enum


class ErrorCode(Enum):
    VALIDATION = "VALIDATION"
    NOT_FOUND = "NOT_FOUND"
    ALREADY_EXISTS = "ALREADY_EXISTS"
    FAILED_PRECONDITION = "FAILED_PRECONDITION"
    PERMISSION_DENIED = "PERMISSION_DENIED"
    UNAVAILABLE = "UNAVAILABLE"
    CONFLICT = "CONFLICT"


class DomainError(Exception):
    def __init__(self, code: ErrorCode, message: str) -> None:
        super().__init__(message)
        self.code = code
        self.message = message


class ValidationError(DomainError):
    """Poarta toate erorile de validare, in forma 'camp: motiv'."""

    def __init__(self, errors: list[str]) -> None:
        super().__init__(ErrorCode.VALIDATION, "\n".join(errors))
        self.errors = errors


def not_found(message: str = "resursa nu exista") -> DomainError:
    return DomainError(ErrorCode.NOT_FOUND, message)


def already_exists(message: str) -> DomainError:
    return DomainError(ErrorCode.ALREADY_EXISTS, message)


def failed_precondition(message: str) -> DomainError:
    return DomainError(ErrorCode.FAILED_PRECONDITION, message)


def permission_denied(message: str = "acces interzis") -> DomainError:
    return DomainError(ErrorCode.PERMISSION_DENIED, message)


def unavailable(message: str = "serviciul upstream este indisponibil") -> DomainError:
    return DomainError(ErrorCode.UNAVAILABLE, message)


def conflict(message: str) -> DomainError:
    return DomainError(ErrorCode.CONFLICT, message)
