import secrets
import uuid
from dataclasses import dataclass
from datetime import UTC, datetime

from course_service.shared.errors import ValidationError

ENROLLMENT_CODE_ALPHABET = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
ENROLLMENT_CODE_LENGTH = 8
MIN_COURSE_NAME_LENGTH = 2
MAX_COURSE_NAME_LENGTH = 150


def normalize_name(name: str) -> str:
    return " ".join(name.split())


def is_valid_uuid(value: str) -> bool:
    try:
        uuid.UUID(value)
    except ValueError:
        return False
    return True


def generate_enrollment_code(length: int = ENROLLMENT_CODE_LENGTH) -> str:
    return "".join(secrets.choice(ENROLLMENT_CODE_ALPHABET) for _ in range(length))


@dataclass
class Course:
    id: str
    name: str
    enrollment_code: str
    professor_id: str
    created_at: datetime
    updated_at: datetime

    @classmethod
    def create(
        cls,
        name: str,
        professor_id: str,
        enrollment_code: str | None = None,
    ) -> Course:
        clean_name = normalize_name(name)
        clean_professor_id = professor_id.strip()

        errors: list[str] = []
        if not clean_name:
            errors.append("name: este obligatoriu")
        elif len(clean_name) < MIN_COURSE_NAME_LENGTH or len(clean_name) > MAX_COURSE_NAME_LENGTH:
            errors.append(
                f"name: trebuie sa aiba intre {MIN_COURSE_NAME_LENGTH} "
                f"si {MAX_COURSE_NAME_LENGTH} caractere"
            )

        if not clean_professor_id:
            errors.append("professor_id: este obligatoriu")
        elif not is_valid_uuid(clean_professor_id):
            errors.append("professor_id: trebuie sa fie un UUID valid")

        if errors:
            raise ValidationError(errors)

        now = datetime.now(UTC)
        return cls(
            id=str(uuid.uuid4()),
            name=clean_name,
            enrollment_code=enrollment_code or generate_enrollment_code(),
            professor_id=str(uuid.UUID(clean_professor_id)),
            created_at=now,
            updated_at=now,
        )
