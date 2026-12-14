# BFF HTTP contract (frontend)

Base URL local: `http://localhost:3001`

Prefix: `/api`

CORS: origin din `CORS_ORIGIN` (default `http://localhost:5173`)

Content-Type pentru request-uri cu body: `application/json`

Auth pe rutele protejate: `Authorization: Bearer <accessToken>`. BFF verifica JWT local (`IDENTITY_JWT_SECRET`) si înainteaza identity metadata catre microservicii.

---

## Auth — register

### `POST /api/auth/register`

Creeaza un cont prin BFF → identity (gRPC).

#### Request body

```json
{
  "email": "ana@example.com",
  "password": "password1",
  "displayName": "Ana"
}
```

| Camp | Tip | Reguli |
|------|-----|--------|
| `email` | string | format email valid |
| `password` | string | minim 8 caractere |
| `displayName` | string | minim 1 caracter |

#### Success — `201 Created`

```json
{
  "userId": "756cc775-aaea-42e1-973a-76b6c339591c",
  "email": "ana@example.com",
  "displayName": "Ana"
}
```

#### Errors

| Status | Cand | Exemplu `message` |
|--------|------|-------------------|
| `400` | body invalid (validare BFF) | array cu erori pe campuri |
| `400` | identity respinge inputul | `"email: invalid format"` |
| `409` | email deja folosit | `"email: already exists"` |
| `503` | identity indisponibil | `"identity service unavailable"` |
| `502` | eroare generica identity | `"identity service error"` |

---

## Auth — login

### `POST /api/auth/login`

Autentificare prin BFF → identity (gRPC). Token-urile vin **in body** (nu cookie).

#### Request body

```json
{
  "email": "ana@example.com",
  "password": "password1"
}
```

| Camp | Tip | Reguli |
|------|-----|--------|
| `email` | string | format email valid |
| `password` | string | minim 8 caractere |

#### Success — `200 OK`

```json
{
  "accessToken": "<jwt>",
  "refreshToken": "<opaque>",
  "userId": "756cc775-aaea-42e1-973a-76b6c339591c",
  "role": "student",
  "expiresAt": 1732036800,
  "refreshExpiresAt": 1732641600
}
```

`expiresAt` / `refreshExpiresAt` = Unix seconds.  
`role` = `student` | `professor` | `administrator` (din identity).

#### Errors

| Status | Cand | Exemplu `message` |
|--------|------|-------------------|
| `400` | body invalid | array cu erori pe campuri |
| `401` | email/parola gresite | `"invalid email or password"` |
| `503` / `502` | identity down / eroare generica | ca la register |

---

## Auth — refresh

### `POST /api/auth/refresh`

Rotește refresh token-ul (identity invalidează pe cel vechi).

#### Request body

```json
{
  "refreshToken": "<opaque>"
}
```

#### Success — `200 OK`

Același shape ca la login (`accessToken`, `refreshToken`, `userId`, `role`, `expiresAt`, `refreshExpiresAt`).

#### Errors

| Status | Cand |
|--------|------|
| `400` | body invalid |
| `401` | refresh invalid / expirat / reutilizat |

---

## Auth — logout

### `POST /api/auth/logout`

Revocă familia refresh token-ului pe identity.

#### Request body

```json
{
  "refreshToken": "<opaque>"
}
```

#### Success — `200 OK`

```json
{ "success": true }
```

---

## Auth — me

### `GET /api/me`

**Nu** există RPC Me pe identity. BFF validează local JWT-ul de access (același `IDENTITY_JWT_SECRET` ca identity).

#### Headers

```
Authorization: Bearer <accessToken>
```

#### Success — `200 OK`

```json
{
  "userId": "756cc775-aaea-42e1-973a-76b6c339591c",
  "role": "student"
}
```

Email / displayName **nu** sunt disponibile pe `/me` (identity nu le pune în JWT).

#### Errors

| Status | Cand |
|--------|------|
| `401` | header lipsa / token invalid / expirat |

---

## Questions & Quizzes

Toate rutele de questions/quizzes cer `Authorization: Bearer <accessToken>`.
BFF verifica JWT local (ca la `/me`) si trimite `x-user-id` / `x-user-role` catre quiz-bank.
`professor` din JWT e mapat la `TEACHER` pe quiz-bank.

### Questions

| Method | Path | Note |
|--------|------|------|
| `GET` | `/api/questions` | query optional: `page`, `pageSize`, `text`, `tag`, `difficulty` |
| `GET` | `/api/questions/export` | intoarce `{ "json": "..." }` |
| `POST` | `/api/questions/import` | body: `{ "json": "..." }` |
| `GET` | `/api/questions/:id` | |
| `POST` | `/api/questions` | `201`; tipuri: `SINGLE_CHOICE`, `TRUE_FALSE`, `MULTIPLE_CHOICE` |
| `PUT` | `/api/questions/:id` | acelasi body ca la create |
| `DELETE` | `/api/questions/:id` | `204` |

### Admin users (identity US-03)

Cer Bearer cu rol `administrator`. Identity primeste metadata `user_id` + `role`.

| Method | Path | Body |
|--------|------|------|
| `PATCH` | `/api/admin/users/:userId/status` | `{ "isActive": true/false }` |
| `PATCH` | `/api/admin/users/:userId/role` | `{ "role": "student" \| "professor" \| "administrator" }` |

### Quizzes

| Method | Path | Note |
|--------|------|------|
| `GET` | `/api/quizzes` | query optional: `page`, `pageSize` |
| `GET` | `/api/quizzes/:id` | |
| `POST` | `/api/quizzes` | `201`; body: `title`, `questionIds`, `settings?` |
| `PATCH` | `/api/quizzes/:id` | body: `{ "title": "..." }` |
| `POST` | `/api/quizzes/:id/questions` | body: `{ "questionId": "..." }` |
| `DELETE` | `/api/quizzes/:id/questions/:questionId` | `204` |
| `PUT` | `/api/quizzes/:id/questions/order` | body: `{ "questionIds": ["..."] }` |
| `PATCH` | `/api/quizzes/:id/settings` | body: `timePerQuestionSeconds`, `speedBonusEnabled` |
| `DELETE` | `/api/quizzes/:id` | `204` |

#### Errors (questions / quizzes)

| Status | Cand |
|--------|------|
| `400` | validare BFF sau `INVALID_ARGUMENT` din quiz-bank |
| `401` | Bearer lipsa / JWT invalid |
| `403` | rol nepermis pe quiz-bank |
| `404` | resursa inexistenta |
| `409` | conflict (ex. intrebare deja in quiz) |
| `412` | preconditie esuata (ex. stergere ultima intrebare) |
| `503` / `502` | quiz-bank indisponibil / eroare generica |

---

## Courses & Groups

Toate rutele de courses cer `Authorization: Bearer <accessToken>`.
BFF verifica JWT local si trimite `x-user-id` / `x-user-role` catre course.
Rolul din JWT se trimite neschimbat (`professor`, `administrator`); course nu accepta `TEACHER`.

| Method | Path | Rol | Note |
|--------|------|-----|------|
| `GET` | `/api/courses` | `administrator`, `professor` | query optional: `page`, `pageSize`, `professorId` (doar admin) |
| `POST` | `/api/courses` | `administrator` | `201`; body: `{ "name", "professorId" }` |
| `GET` | `/api/courses/:id` | `administrator`, `professor` | include `enrollmentCode` |
| `GET` | `/api/courses/:id/groups` | `administrator` | query optional: `page`, `pageSize` |
| `POST` | `/api/courses/:id/groups` | `administrator` | `201`; body: `{ "name" }` |

`GET /api/courses` pentru `professor` intoarce doar cursurile lui (course forțează `professor_id` = caller).
Studenții primesc `403` pe aceste rute; BFF nu expune lista admin către student.

#### Success shapes

```json
{
  "courses": [
    {
      "id": "course-1",
      "name": "Sisteme Distribuite",
      "enrollmentCode": "AB12CD34",
      "professorId": "teacher-1",
      "createdAt": "2026-12-01T10:00:00Z",
      "updatedAt": "2026-12-01T10:00:00Z"
    }
  ],
  "total": 1
}
```

```json
{
  "groups": [
    {
      "id": "group-1",
      "courseId": "course-1",
      "name": "Grupa 101",
      "createdAt": "2026-12-01T11:00:00Z",
      "updatedAt": "2026-12-01T11:00:00Z"
    }
  ],
  "total": 1
}
```

#### Errors (courses / groups)

| Status | Cand | Exemplu `message` |
|--------|------|-------------------|
| `400` | validare BFF sau `INVALID_ARGUMENT` | `name must be longer than or equal to 2 characters` |
| `401` | Bearer lipsa / JWT invalid | `missing access token` |
| `403` | rol nepermis pe BFF sau pe course | `acces permis doar administratorilor` |
| `404` | curs / grupa inexistenta | `cursul nu exista` |
| `409` | nume duplicat / conflict | `numele cursului exista deja` |
| `412` | profesor inactiv / fara rol professor | `profesorul asignat este inactiv sau nu are rolul professor` |
| `503` / `502` | course indisponibil / eroare generica | `course service unavailable` |

### Blocaje (inca fara rute BFF)

Acestea asteapta RPC-uri / modele in microservicii; BFF nu le fakeneste:

| Nevoie FE | Serviciu | Ce lipseste | Erori asteptate cand exista |
|-----------|----------|-------------|-----------------------------|
| Student: cursurile / grupele mele | `course` | RPC student-scoped (`ListStudentCourses` / `ListStudentGroups` sau echivalent) + membership | `401` / `403` pe rol gresit |
| Student: enroll cu cod | `course` | RPC `EnrollStudent` + tabel enrollment (US-05) | cod invalid → `404` cu mesaj clar; deja inscris → `409` cu mesaj clar |
| Admin: lista profesori pentru create-course | `identity` | RPC `ListUsers` / `ListProfessors` (acum exista doar `GetUser` pe id) | `403` pentru non-admin |

---

## Exemple curl

```bash
# login
curl -s -X POST http://localhost:3001/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"ana@example.com","password":"password1"}'

# list questions (Bearer obligatoriu)
curl -s 'http://localhost:3001/api/questions?page=1&pageSize=20' \
  -H 'Authorization: Bearer ACCESS_TOKEN'

# create question
curl -s -X POST http://localhost:3001/api/questions \
  -H 'Authorization: Bearer ACCESS_TOKEN' \
  -H 'Content-Type: application/json' \
  -d '{"type":"SINGLE_CHOICE","text":"2+2?","options":[{"text":"3","isCorrect":false},{"text":"4","isCorrect":true}],"difficulty":"EASY","tags":["math"]}'

# list quizzes
curl -s 'http://localhost:3001/api/quizzes' \
  -H 'Authorization: Bearer ACCESS_TOKEN'

# create quiz
curl -s -X POST http://localhost:3001/api/quizzes \
  -H 'Authorization: Bearer ACCESS_TOKEN' \
  -H 'Content-Type: application/json' \
  -d '{"title":"Seminar 1","questionIds":["REPLACE_WITH_QUESTION_ID"],"settings":{"timePerQuestionSeconds":45,"speedBonusEnabled":true}}'
```

