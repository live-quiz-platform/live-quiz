import uuid
from dataclasses import dataclass
from datetime import UTC, datetime

from course_service.courses.domain.course import is_valid_uuid, normalize_name
from course_service.shared.errors import ValidationError

MIN_GROUP_NAME_LENGTH = 1
MAX_GROUP_NAME_LENGTH = 100


@dataclass
class Group:
    id: str
    course_id: str
    name: str
    created_at: datetime
    updated_at: datetime

    @classmethod
    def create(cls, course_id: str, name: str) -> Group:
        clean_course_id = course_id.strip()
        clean_name = normalize_name(name)

        errors: list[str] = []
        if not clean_course_id:
            errors.append("course_id: este obligatoriu")
        elif not is_valid_uuid(clean_course_id):
            errors.append("course_id: trebuie sa fie un UUID valid")

        if not clean_name:
            errors.append("name: este obligatoriu")
        elif len(clean_name) > MAX_GROUP_NAME_LENGTH:
            errors.append(f"name: trebuie sa aiba cel mult {MAX_GROUP_NAME_LENGTH} caractere")

        if errors:
            raise ValidationError(errors)

        now = datetime.now(UTC)
        return cls(
            id=str(uuid.uuid4()),
            course_id=str(uuid.UUID(clean_course_id)),
            name=clean_name,
            created_at=now,
            updated_at=now,
        )
