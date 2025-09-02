import express from 'express';
const { Router } = express;
type Request = express.Request;
type Response = express.Response;
import { Database } from 'sqlite';

export const userRouter = Router();

/**
 * @swagger
 * components:
 *   schemas:
 *     User:
 *       type: object
 *       properties:
 *         user_id:
 *           type: integer
 *           description: Unique identifier for the user
 *         username:
 *           type: string
 *           description: User's unique username
 *       required:
 *         - username
 *     CreateUserRequest:
 *       type: object
 *       properties:
 *         username:
 *           type: string
 *           description: The user's unique username
 *       required:
 *         - username
 *     CreateUserResponse:
 *       type: object
 *       properties:
 *         message:
 *           type: string
 *           description: Success message
 *         userId:
 *           type: integer
 *           description: ID of the created user
 *     UserWithAccounts:
 *       type: object
 *       properties:
 *         user_id:
 *           type: integer
 *         username:
 *           type: string
 *         accounts:
 *           type: array
 *           items:
 *             $ref: '#/components/schemas/AccountWithCards'
 *     AccountWithCards:
 *       type: object
 *       properties:
 *         account_id:
 *           type: integer
 *         user_id:
 *           type: integer
 *         account_type:
 *           type: string
 *           enum: [debit, investment]
 *         balance:
 *           type: number
 *         status:
 *           type: string
 *           enum: [active, blocked]
 *         cards:
 *           type: array
 *           items:
 *             $ref: '#/components/schemas/Card'
 *     Card:
 *       type: object
 *       properties:
 *         card_id:
 *           type: integer
 *         account_id:
 *           type: integer
 *         card_number:
 *           type: string
 *         status:
 *           type: string
 *           enum: [active, blocked]
 *     ErrorResponse:
 *       type: object
 *       properties:
 *         error:
 *           type: string
 *           description: Error message
 *         details:
 *           type: string
 *           description: Additional error details (optional)
 */

/**
 * @swagger
 * tags:
 *   name: Users
 *   description: User management operations
 */

/**
 * @swagger
 * /api/users:
 *   post:
 *     summary: Create a new user
 *     description: Creates a new user with a unique username
 *     tags: [Users]
 *     requestBody:
 *       required: true
 *       content:
 *         application/json:
 *           schema:
 *             $ref: '#/components/schemas/CreateUserRequest'
 *     responses:
 *       201:
 *         description: User created successfully
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/CreateUserResponse'
 *       400:
 *         description: Username is required
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/ErrorResponse'
 *       409:
 *         description: User with this username already exists
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/ErrorResponse'
 *       500:
 *         description: Server error
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/ErrorResponse'
 */
userRouter.post('/', async (req: Request, res: Response) => {
  const { username } = req.body;
  const db = (req as any).db as Database;
  if (!username) {
    return res.status(400).json({ error: 'Username is required' });
  }
  try {
    const result = await db.run('INSERT INTO users (username) VALUES (?)', [
      username,
    ]);
    res
      .status(201)
      .json({ message: 'User created successfully', userId: result.lastID });
  } catch (error: any) {
    if (error.message.includes('UNIQUE constraint failed')) {
      return res
        .status(409)
        .json({ error: 'User with this username already exists' });
    }
    res
      .status(500)
      .json({ error: 'Failed to create user', details: error.message });
  }
});

/**
 * @swagger
 * /api/users:
 *   get:
 *     summary: Get all users
 *     description: Retrieves a list of all users with their IDs
 *     tags: [Users]
 *     responses:
 *       200:
 *         description: List of all users retrieved successfully
 *         content:
 *           application/json:
 *             schema:
 *               type: array
 *               items:
 *                 $ref: '#/components/schemas/User'
 *       500:
 *         description: Server error
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/ErrorResponse'
 */
userRouter.get('/', async (req: Request, res: Response) => {
  const db = (req as any).db as Database;
  try {
    const users = await db.all('SELECT user_id, username FROM users ORDER BY user_id');
    res.json(users);
  } catch (error: any) {
    res
      .status(500)
      .json({ error: 'Failed to get users', details: error.message });
  }
});

/**
 * @swagger
 * /api/users/{userId}:
 *   get:
 *     summary: Get user data by ID
 *     description: Retrieves user information including all accounts and cards
 *     tags: [Users]
 *     parameters:
 *       - in: path
 *         name: userId
 *         required: true
 *         schema:
 *           type: integer
 *         description: ID of the user to retrieve
 *     responses:
 *       200:
 *         description: User data retrieved successfully
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/UserWithAccounts'
 *       404:
 *         description: User not found
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/ErrorResponse'
 *       500:
 *         description: Server error
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/ErrorResponse'
 */
userRouter.get('/:userId', async (req: Request, res: Response) => {
  const { userId } = req.params;
  const db = (req as any).db as Database;
  try {
    const user = await db.get('SELECT * FROM users WHERE user_id = ?', [
      userId,
    ]);
    if (!user) {
      return res.status(404).json({ error: 'User not found' });
    }
    const accounts = await db.all('SELECT * FROM accounts WHERE user_id = ?', [
      userId,
    ]);
    const accountsWithCards = await Promise.all(
      accounts.map(async (account: any) => {
        const cards = await db.all('SELECT * FROM cards WHERE account_id = ?', [
          account.account_id,
        ]);
        return { ...account, cards };
      })
    );
    res.json({ ...user, accounts: accountsWithCards });
  } catch (error: any) {
    res
      .status(500)
      .json({ error: 'Failed to get user data', details: error.message });
  }
});
