from __future__ import annotations

import json
from typing import Protocol

from quiz_bank.questions.domain.question import (
    Difficulty,
    OptionInput,
    Question,
    QuestionType,
)
from quiz_bank.shared.errors import ValidationError, not_found

DEFAULT_PAGE_SIZE = 20
MAX_PAGE_SIZE = 100


class QuestionRepository(Protocol):
    def add(self, question: Question) -> Question: ...

    def get(self, question_id: str, owner_id: str) -> Question | None: ...

    def save(self, question: Question) -> None: ...

    def delete(self, question_id: str, owner_id: str) -> bool: ...

    def list(
        self,
        owner_id: str,
        skip: int,
        limit: int,
        text: str | None = None,
        tag: str | None = None,
        difficulty: Difficulty | None = None,
    ) -> tuple[list[Question], int]: ...

    def export(self, owner_id: str) -> list[Question]: ...


class QuestionService:
    def __init__(self, repository: QuestionRepository) -> None:
        self._repo = repository

    def create(
        self,
        owner_id: str,
        type: QuestionType | None,
        text: str,
        options: list[OptionInput],
        difficulty: Difficulty | None = None,
        tags: list[str] | None = None,
    ) -> Question:
        question = Question.create(owner_id, type, text, options, difficulty, tags)
        return self._repo.add(question)

    def update(
        self,
        owner_id: str,
        question_id: str,
        type: QuestionType | None,
        text: str,
        options: list[OptionInput],
        difficulty: Difficulty | None = None,
        tags: list[str] | None = None,
    ) -> Question:
        question = self.get(owner_id, question_id)
        question.update(type, text, options, difficulty, tags)
        self._repo.save(question)
        return question

    def delete(self, owner_id: str, question_id: str) -> None:
        if not self._repo.delete(question_id, owner_id):
            raise not_found("intrebarea nu exista")

    def get(self, owner_id: str, question_id: str) -> Question:
        question = self._repo.get(question_id, owner_id)
        if question is None:
            raise not_found("intrebarea nu exista")
        return question

    def list(
        self,
        owner_id: str,
        page: int,
        page_size: int,
        text: str | None = None,
        tag: str | None = None,
        difficulty: Difficulty | None = None,
    ) -> tuple[list[Question], int]:
        page = max(page, 1)
        if page_size <= 0:
            page_size = DEFAULT_PAGE_SIZE
        page_size = min(page_size, MAX_PAGE_SIZE)
        return self._repo.list(
            owner_id,
            (page - 1) * page_size,
            page_size,
            text=text,
            tag=tag,
            difficulty=difficulty,
        )

    def import_json(self, owner_id: str, json_text: str) -> tuple[int, list[tuple[int, list[str]]]]:
        try:
            raw_items = json.loads(json_text)
        except json.JSONDecodeError:
            return 0, [(0, ["json: format invalid"])]
        if not isinstance(raw_items, list):
            return 0, [(0, ["json: trebuie sa fie un array"])]

        imported = 0
        errors: list[tuple[int, list[str]]] = []
        for position, raw in enumerate(raw_items, start=1):
            if not isinstance(raw, dict):
                errors.append((position, ["item: trebuie sa fie un obiect"]))
                continue

            try:
                type_value = str(raw.get("type", "")).upper()
                question_type = QuestionType(type_value)
            except ValueError:
                errors.append((position, ["type: este obligatoriu sau invalid"]))
                continue

            difficulty = None
            if raw.get("difficulty"):
                try:
                    difficulty = Difficulty(str(raw["difficulty"]).upper())
                except ValueError:
                    errors.append((position, ["difficulty: este invalida"]))
                    continue

            try:
                options = [
                    OptionInput(
                        text=str(option.get("text", "")),
                        is_correct=bool(option.get("isCorrect", False)),
                    )
                    for option in raw.get("options", [])
                    if isinstance(option, dict)
                ]
                self.create(
                    owner_id,
                    question_type,
                    str(raw.get("text", "")),
                    options,
                    difficulty=difficulty,
                    tags=[str(tag) for tag in raw.get("tags", [])]
                    if isinstance(raw.get("tags", []), list)
                    else [],
                )
                imported += 1
            except ValidationError as exc:
                errors.append((position, exc.errors))

        return imported, errors

    def export(self, owner_id: str) -> str:
        questions = self._repo.export(owner_id)
        data = [
            {
                "type": question.type.value,
                "text": question.text,
                "options": [
                    {"text": option.text, "isCorrect": option.is_correct}
                    for option in question.options
                ],
                "difficulty": question.difficulty.value if question.difficulty else None,
                "tags": list(question.tags),
            }
            for question in questions
        ]
        return json.dumps(data, ensure_ascii=False)
