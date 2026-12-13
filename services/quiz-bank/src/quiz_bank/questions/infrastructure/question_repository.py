from __future__ import annotations

import re
from typing import Any

from bson import ObjectId
from bson.errors import InvalidId
from pymongo.collection import Collection

from quiz_bank.questions.domain.question import (
    AnswerOption,
    Difficulty,
    Question,
    QuestionType,
)
from quiz_bank.shared.errors import conflict, not_found


def _oid(value: str) -> ObjectId | None:
    try:
        return ObjectId(value)
    except (InvalidId, TypeError):
        return None


def _to_document(question: Question, version: int) -> dict[str, Any]:
    return {
        "ownerId": question.owner_id,
        "type": question.type.value,
        "text": question.text,
        "options": [
            {"id": o.id, "text": o.text, "isCorrect": o.is_correct} for o in question.options
        ],
        "difficulty": question.difficulty.value if question.difficulty else None,
        "tags": list(question.tags),
        "createdAt": question.created_at,
        "updatedAt": question.updated_at,
        "version": version,
    }


def _from_document(doc: dict[str, Any]) -> Question:
    difficulty = doc.get("difficulty")
    return Question(
        id=str(doc["_id"]),
        owner_id=doc["ownerId"],
        type=QuestionType(doc["type"]),
        text=doc["text"],
        options=[
            AnswerOption(id=o["id"], text=o["text"], is_correct=o["isCorrect"])
            for o in doc["options"]
        ],
        difficulty=Difficulty(difficulty) if difficulty else None,
        tags=list(doc.get("tags", [])),
        created_at=doc["createdAt"],
        updated_at=doc["updatedAt"],
        version=doc.get("version", 0),
    )


class MongoQuestionRepository:
    def __init__(self, collection: Collection) -> None:
        self._col = collection

    def add(self, question: Question) -> Question:
        question.version = 0
        result = self._col.insert_one(_to_document(question, question.version))
        question.id = str(result.inserted_id)
        return question

    def get(self, question_id: str, owner_id: str) -> Question | None:
        oid = _oid(question_id)
        if oid is None:
            return None
        doc = self._col.find_one({"_id": oid, "ownerId": owner_id})
        return _from_document(doc) if doc else None

    def save(self, question: Question) -> None:
        oid = _oid(question.id or "")
        if oid is None:
            raise not_found("intrebarea nu exista")
        result = self._col.replace_one(
            {"_id": oid, "ownerId": question.owner_id, "version": question.version},
            _to_document(question, question.version + 1),
        )
        if result.matched_count == 1:
            question.version += 1
            return
        if self._col.count_documents({"_id": oid, "ownerId": question.owner_id}, limit=1) == 0:
            raise not_found("intrebarea nu exista")
        raise conflict("intrebarea a fost modificata intre timp, reincarca si reincearca")

    def delete(self, question_id: str, owner_id: str) -> bool:
        oid = _oid(question_id)
        if oid is None:
            return False
        result = self._col.delete_one({"_id": oid, "ownerId": owner_id})
        return result.deleted_count == 1

    def list(
        self,
        owner_id: str,
        skip: int,
        limit: int,
        text: str | None = None,
        tag: str | None = None,
        difficulty: Difficulty | None = None,
    ) -> tuple[list[Question], int]:
        query: dict[str, Any] = {"ownerId": owner_id}
        if text:
            query["text"] = {"$regex": re.escape(text), "$options": "i"}
        if tag:
            query["tags"] = tag
        if difficulty:
            query["difficulty"] = difficulty.value
        total = self._col.count_documents(query)
        cursor = self._col.find(query).sort("_id", 1).skip(skip).limit(limit)
        return [_from_document(d) for d in cursor], total

    def export(self, owner_id: str) -> list[Question]:
        cursor = self._col.find({"ownerId": owner_id}).sort("_id", 1)
        return [_from_document(doc) for doc in cursor]