import express from 'express';
const { Router } = express;
type Request = express.Request;
type Response = express.Response;
import { Database } from 'sqlite';

export const accountRouter = Router();

/**
 * @swagger
 * components:
 *   schemas:
 *     CreateAccountRequest:
 *       type: object
 *       properties:
 *         userId:
 *           type: integer
 *           description: ID of the user who owns the account
 *         accountType:
 *           type: string
 *           enum: [debit, investment]
 *           description: Type of account to create
 *         initialBalance:
 *           type: number
 *           default: 0
 *           description: Initial balance for the account
 *         cardNumber:
 *           type: string
 *           description: Card number for the account
 *         status:
 *           type: string
 *           enum: [active, blocked]
 *           default: active
 *           description: Account status
 *       required:
 *         - userId
 *         - accountType
 *         - cardNumber
 *     CreateAccountResponse:
 *       type: object
 *       properties:
 *         message:
 *           type: string
 *           description: Success message
 *         accountId:
 *           type: integer
 *           description: ID of the created account
 *         cardNumber:
 *           type: string
 *           description: Card number for the account
 *     Account:
 *       type: object
 *       properties:
 *         account_id:
 *           type: integer
 *           description: Unique identifier for the account
 *         user_id:
 *           type: integer
 *           description: ID of the user who owns the account
 *         account_type:
 *           type: string
 *           enum: [debit, investment]
 *           description: Type of account
 *         balance:
 *           type: number
 *           description: Current account balance
 *         status:
 *           type: string
 *           enum: [active, blocked]
 *           description: Account status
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
 *     AccountBalance:
 *       type: object
 *       properties:
 *         account_id:
 *           type: integer
 *         balance:
 *           type: number
 *         status:
 *           type: string
 *           enum: [active, blocked]
 *         account_type:
 *           type: string
 *           enum: [debit, investment]
 */

/**
 * @swagger
 * tags:
 *   name: Accounts
 *   description: Account and card management operations
 */

/**
 * @swagger
 * /api/accounts:
 *   post:
 *     summary: Create a new account and card
 *     description: Creates a new account for a user with an associated card
 *     tags: [Accounts]
 *     requestBody:
 *       required: true
 *       content:
 *         application/json:
 *           schema:
 *             $ref: '#/components/schemas/CreateAccountRequest'
 *     responses:
 *       201:
 *         description: Account and card created successfully
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/CreateAccountResponse'
 *       400:
 *         description: Invalid input - userId, accountType, and cardNumber are required
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/ErrorResponse'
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
accountRouter.post('/', async (req: Request, res: Response) => {
  const { userId, accountType, initialBalance, cardNumber, status } = req.body;
  const db = (req as any).db as Database;
  if (!userId || !accountType || !cardNumber) {
    return res
      .status(400)
      .json({ error: 'userId, accountType, and cardNumber are required' });
  }
  try {
    const user = await db.get('SELECT user_id FROM users WHERE user_id = ?', [
      userId,
    ]);
    if (!user) {
      return res.status(404).json({ error: 'User not found' });
    }
    const result = await db.run(
      'INSERT INTO accounts (user_id, account_type, balance, status) VALUES (?, ?, ?, ?)',
      [userId, accountType, initialBalance || 0, status || 'active']
    );
    const accountId = result.lastID;
    await db.run(
      'INSERT INTO cards (account_id, card_number, status) VALUES (?, ?, ?)',
      [accountId, cardNumber, status || 'active']
    );
    res.status(201).json({
      message: 'Account and card created successfully',
      accountId,
      cardNumber,
    });
  } catch (error: any) {
    res
      .status(500)
      .json({ error: 'Failed to create account/card', details: error.message });
  }
});



/**
 * @swagger
 * /api/accounts/{accountId}:
 *   get:
 *     summary: Get account by ID
 *     description: Retrieves detailed information about a specific account
 *     tags: [Accounts]
 *     parameters:
 *       - in: path
 *         name: accountId
 *         required: true
 *         schema:
 *           type: integer
 *         description: ID of the account to retrieve
 *     responses:
 *       200:
 *         description: Account details retrieved successfully
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/AccountWithCards'
 *       404:
 *         description: Account not found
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
accountRouter.get('/:accountId', async (req: Request, res: Response) => {
  const { accountId } = req.params;
  const db = (req as any).db as Database;
  try {
    const account = await db.get('SELECT * FROM accounts WHERE account_id = ?', [
      accountId,
    ]);
    if (!account) {
      return res.status(404).json({ error: 'Account not found' });
    }
    const cards = await db.all('SELECT * FROM cards WHERE account_id = ?', [
      accountId,
    ]);
    res.json({ ...account, cards });
  } catch (error: any) {
    res
      .status(500)
      .json({ error: 'Failed to get account', details: error.message });
  }
});



/**
 * @swagger
 * /api/accounts/card/{cardNumber}:
 *   get:
 *     summary: Get account by card number
 *     description: Retrieves account information using a card number
 *     tags: [Accounts]
 *     parameters:
 *       - in: path
 *         name: cardNumber
 *         required: true
 *         schema:
 *           type: string
 *         description: Card number to look up
 *     responses:
 *       200:
 *         description: Account details retrieved successfully
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/AccountWithCards'
 *       404:
 *         description: Card not found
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
accountRouter.get('/card/:cardNumber', async (req: Request, res: Response) => {
  const { cardNumber } = req.params;
  const db = (req as any).db as Database;
  try {
    const card = await db.get('SELECT * FROM cards WHERE card_number = ?', [
      cardNumber,
    ]);
    if (!card) {
      return res.status(404).json({ error: 'Card not found' });
    }
    const account = await db.get('SELECT * FROM accounts WHERE account_id = ?', [
      card.account_id,
    ]);
    const allCards = await db.all('SELECT * FROM cards WHERE account_id = ?', [
      card.account_id,
    ]);
    res.json({ ...account, cards: allCards });
  } catch (error: any) {
    res
      .status(500)
      .json({ error: 'Failed to get account by card', details: error.message });
  }
});
