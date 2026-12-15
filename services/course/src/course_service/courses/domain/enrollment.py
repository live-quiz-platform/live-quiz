import uuid
from dataclasses import dataclass
from datetime import UTC, datetime

from course_service.shared.errors import ValidationError


@dataclass(frozen=True)
class Enrollment:
    course_id: str
    student_id: str
    enrolled_at: datetime

    @classmethod
    def create(cls, course_id: str, student_id: str) -> Enrollment:
        errors: list[str] = []
        normalized_course_id = course_id.strip()
        normalized_student_id = student_id.strip()

        try:
            normalized_course_id = str(uuid.UUID(normalized_course_id))
        except ValueError:
            errors.append("course_id: trebuie sa fie un UUID valid")

        try:
            normalized_student_id = str(uuid.UUID(normalized_student_id))
        except ValueError:
            errors.append("student_id: trebuie sa fie un UUID valid")

        if errors:
            raise ValidationError(errors)

        return cls(
            course_id=normalized_course_id,
            student_id=normalized_student_id,
            enrolled_at=datetime.now(UTC),
        )
