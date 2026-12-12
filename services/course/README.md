# course

Microserviciu gRPC pentru gestionarea cursurilor și grupelor (US-04). Expune doar gRPC (port `50053`), persistă datele în PostgreSQL (`course_db`) și validează existența și rolul profesorilor prin serviciul `identity` (gRPC).

## Structură

- `src/course_service/courses/domain/`: entitățile `Course` și `Group`, validări și generarea codului unic de înscriere.
- `src/course_service/courses/application/`: `CourseService`, `GroupService` și porturile (`CourseRepository`, `GroupRepository`, `IdentityClient`).
- `src/course_service/courses/infrastructure/`: `PostgresCourseRepository`, `PostgresGroupRepository` și `GrpcIdentityClient`.
- `src/course_service/courses/grpc/`: `CourseServicer` și maparea mesajelor Protobuf.
- `src/course_service/shared/`: erori de domeniu, mapare gRPC, `AuthInterceptor`.
- `migrations/`: migrări PostgreSQL (`000001_create_courses_and_groups`).
- Contract: [`proto/course/v1/course.proto`](../../proto/course/v1/course.proto).

## Pornire locală

Din rădăcina repo-ului:

```bash
docker compose up -d postgres course-migrate identity
cd services/course
python3 -m venv .venv
source .venv/bin/activate
pip install -e ".[dev]"
cd ../..
PYTHON=services/course/.venv/bin/python bash scripts/gen_course_proto.sh
cd services/course
python -m course_service.main
```

În Docker: `docker compose up -d --build course` (din rădăcină).

## Teste

Din `services/course`, cu `.venv` activ:

```bash
ruff check .
pytest tests/unit -q
pytest -q --cov
```

Testele de integrare PostgreSQL folosesc aceeași configurație de conexiune ca serviciul (`COURSE_DATABASE_URL` sau variabilele `POSTGRES_*` / `COURSE_DB_PASSWORD`). De exemplu, cu PostgreSQL-ul pornit prin Docker Compose:

```bash
POSTGRES_HOST=localhost \
POSTGRES_DB_PORT=5432 \
POSTGRES_USER_COURSE=course_app \
COURSE_DB_PASSWORD=change_me_course \
POSTGRES_COURSE_DB=course_db \
POSTGRES_SSL_MODE=disable \
pytest tests/integration -q
```

## Autorizare și coduri de eroare gRPC

Metadata gRPC obligatorie: `x-user-id` și `x-user-role`.

- Lipsa metadata: `UNAUTHENTICATED`
- Operații de scriere (`CreateCourse`, `CreateGroup`) fără rol `administrator`: `PERMISSION_DENIED`
- Validare request / câmpuri invalide: `INVALID_ARGUMENT`
- Curs, grupă sau profesor inexistent: `NOT_FOUND`
- Nume curs duplicat sau nume grupă duplicat în curs: `ALREADY_EXISTS`
- Profesor inactiv sau utilizator fără rol `professor`: `FAILED_PRECONDITION`
- Serviciul `identity` indisponibil: `UNAVAILABLE`
