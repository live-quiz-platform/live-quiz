import { QuizBankClient } from './quiz-bank.client';
import { QuizBankService } from './quiz-bank.service';

function mockClient(): jest.Mocked<QuizBankClient> {
  return {
    listQuestions: jest.fn(),
    getQuestion: jest.fn(),
    createQuestion: jest.fn(),
    updateQuestion: jest.fn(),
    deleteQuestion: jest.fn(),
    exportQuestions: jest.fn(),
    importQuestions: jest.fn(),
    listQuizzes: jest.fn(),
    getQuiz: jest.fn(),
    createQuiz: jest.fn(),
    updateQuizTitle: jest.fn(),
    addQuestionToQuiz: jest.fn(),
    removeQuestionFromQuiz: jest.fn(),
    reorderQuizQuestions: jest.fn(),
    updateQuizSettings: jest.fn(),
    deleteQuiz: jest.fn(),
  };
}

describe('QuizBankService', () => {
  const identity = { userId: 'teacher-1', role: 'professor' };
  const quizBankClient = mockClient();
  const service = new QuizBankService(quizBankClient);

  beforeEach(() => {
    jest.clearAllMocks();
  });

  it('lists questions through the quiz-bank client', async () => {
    quizBankClient.listQuestions.mockResolvedValue({
      questions: [],
      total: 0,
    });

    await expect(
      service.listQuestions(identity, { page: 1, pageSize: 20, text: 'alg' }),
    ).resolves.toEqual({
      questions: [],
      total: 0,
    });

    expect(quizBankClient.listQuestions).toHaveBeenCalledWith(identity, {
      page: 1,
      pageSize: 20,
      text: 'alg',
    });
  });

  it('gets a question through the quiz-bank client', async () => {
    quizBankClient.getQuestion.mockResolvedValue({
      id: 'q1',
      ownerId: identity.userId,
      type: 'SINGLE_CHOICE',
      text: '2+2?',
      options: [],
      tags: [],
    });

    await expect(service.getQuestion(identity, 'q1')).resolves.toMatchObject({
      id: 'q1',
    });
    expect(quizBankClient.getQuestion).toHaveBeenCalledWith(identity, 'q1');
  });

  it('creates a question through the quiz-bank client', async () => {
    const input = {
      type: 'SINGLE_CHOICE' as const,
      text: '2+2?',
      options: [
        { text: '3', isCorrect: false },
        { text: '4', isCorrect: true },
      ],
      difficulty: 'EASY' as const,
      tags: ['math'],
    };

    quizBankClient.createQuestion.mockResolvedValue({
      id: 'q1',
      ownerId: identity.userId,
      type: 'SINGLE_CHOICE',
      text: '2+2?',
      options: [
        { id: 'o1', text: '3', isCorrect: false },
        { id: 'o2', text: '4', isCorrect: true },
      ],
      difficulty: 'EASY',
      tags: ['math'],
    });

    await expect(service.createQuestion(identity, input)).resolves.toMatchObject({
      id: 'q1',
      text: '2+2?',
    });

    expect(quizBankClient.createQuestion).toHaveBeenCalledWith(identity, input);
  });

  it('updates and deletes questions through the quiz-bank client', async () => {
    const input = {
      type: 'MULTIPLE_CHOICE' as const,
      text: 'Prime?',
      options: [
        { text: '2', isCorrect: true },
        { text: '3', isCorrect: true },
        { text: '4', isCorrect: false },
      ],
    };

    quizBankClient.updateQuestion.mockResolvedValue({
      id: 'q1',
      ownerId: identity.userId,
      type: 'MULTIPLE_CHOICE',
      text: 'Prime?',
      options: [],
      tags: [],
    });
    quizBankClient.deleteQuestion.mockResolvedValue(undefined);

    await expect(
      service.updateQuestion(identity, 'q1', input),
    ).resolves.toMatchObject({ id: 'q1', type: 'MULTIPLE_CHOICE' });
    await expect(service.deleteQuestion(identity, 'q1')).resolves.toBeUndefined();

    expect(quizBankClient.updateQuestion).toHaveBeenCalledWith(
      identity,
      'q1',
      input,
    );
    expect(quizBankClient.deleteQuestion).toHaveBeenCalledWith(identity, 'q1');
  });

  it('gets a quiz through the quiz-bank client', async () => {
    quizBankClient.getQuiz.mockResolvedValue({
      id: 'quiz-1',
      ownerId: identity.userId,
      title: 'Seminar 1',
      questions: [],
      settings: {
        timePerQuestionSeconds: 30,
        speedBonusEnabled: false,
      },
    });

    await expect(service.getQuiz(identity, 'quiz-1')).resolves.toMatchObject({
      id: 'quiz-1',
      title: 'Seminar 1',
    });

    expect(quizBankClient.getQuiz).toHaveBeenCalledWith(identity, 'quiz-1');
  });

  it('lists and administers quizzes through the quiz-bank client', async () => {
    const quiz = {
      id: 'quiz-1',
      ownerId: identity.userId,
      title: 'Seminar 1',
      questions: [],
      settings: {
        timePerQuestionSeconds: 45,
        speedBonusEnabled: true,
      },
    };

    quizBankClient.listQuizzes.mockResolvedValue({ quizzes: [quiz], total: 1 });
    quizBankClient.createQuiz.mockResolvedValue(quiz);
    quizBankClient.updateQuizTitle.mockResolvedValue({
      ...quiz,
      title: 'Updated',
    });
    quizBankClient.addQuestionToQuiz.mockResolvedValue(quiz);
    quizBankClient.removeQuestionFromQuiz.mockResolvedValue(quiz);
    quizBankClient.reorderQuizQuestions.mockResolvedValue(quiz);
    quizBankClient.updateQuizSettings.mockResolvedValue(quiz);
    quizBankClient.deleteQuiz.mockResolvedValue(undefined);

    await expect(service.listQuizzes(identity, 1, 10)).resolves.toEqual({
      quizzes: [quiz],
      total: 1,
    });
    await expect(
      service.createQuiz(identity, {
        title: 'Seminar 1',
        questionIds: ['q1'],
        settings: quiz.settings,
      }),
    ).resolves.toMatchObject({ id: 'quiz-1' });
    await expect(
      service.updateQuizTitle(identity, 'quiz-1', 'Updated'),
    ).resolves.toMatchObject({ title: 'Updated' });
    await expect(
      service.addQuestionToQuiz(identity, 'quiz-1', 'q2'),
    ).resolves.toMatchObject({ id: 'quiz-1' });
    await expect(
      service.removeQuestionFromQuiz(identity, 'quiz-1', 'q2'),
    ).resolves.toMatchObject({ id: 'quiz-1' });
    await expect(
      service.reorderQuizQuestions(identity, 'quiz-1', ['q1']),
    ).resolves.toMatchObject({ id: 'quiz-1' });
    await expect(
      service.updateQuizSettings(identity, 'quiz-1', quiz.settings),
    ).resolves.toMatchObject({ id: 'quiz-1' });
    await expect(service.deleteQuiz(identity, 'quiz-1')).resolves.toBeUndefined();
  });
});
