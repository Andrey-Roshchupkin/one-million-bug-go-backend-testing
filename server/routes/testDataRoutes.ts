import express from 'express';
const { Router } = express;
type Request = express.Request;
type Response = express.Response;
import { generateTestData } from '../generateData';

export const testDataRouter = Router();

/**
 * @swagger
 * components:
 *   schemas:
 *     GenerateTestDataRequest:
 *       type: object
 *       properties:
 *         numberOfUsers:
 *           type: integer
 *           minimum: 1
 *           maximum: 100
 *           default: 5
 *           description: Number of users to generate
 *         accountsPerUser:
 *           type: integer
 *           minimum: 1
 *           maximum: 10
 *           default: 2
 *           description: Number of accounts per user
 *         balanceMin:
 *           type: number
 *           minimum: 0
 *           default: 1000
 *           description: Minimum initial balance for accounts
 *         balanceMax:
 *           type: number
 *           minimum: 0
 *           default: 10000
 *           description: Maximum initial balance for accounts
 *     GenerateTestDataResponse:
 *       type: object
 *       properties:
 *         message:
 *           type: string
 *           description: Success message with generation details
 *     TestDataSummary:
 *       type: object
 *       properties:
 *         users:
 *           type: array
 *           items:
 *             $ref: '#/components/schemas/User'
 *           description: Generated users
 *         accounts:
 *           type: array
 *           items:
 *             $ref: '#/components/schemas/Account'
 *           description: Generated accounts
 *         cards:
 *           type: array
 *           items:
 *             $ref: '#/components/schemas/Card'
 *           description: Generated cards
 */

/**
 * @swagger
 * tags:
 *   name: Test Data
 *   description: Test data generation for development and testing
 */

/**
 * @swagger
 * /api/generate-test-data:
 *   post:
 *     summary: Generate test data
 *     description: |
 *       Generates sample users, accounts, and cards for testing purposes.
 *       
 *       This endpoint creates:
 *       - Random users with unique usernames
 *       - Multiple accounts per user (debit and investment)
 *       - Cards associated with each account
 *       - Random initial balances within the specified range
 *       
 *       **Note:** This will add to existing data, not replace it.
 *     tags: [Test Data]
 *     requestBody:
 *       required: false
 *       content:
 *         application/json:
 *           schema:
 *             $ref: '#/components/schemas/GenerateTestDataRequest'
 *     responses:
 *       200:
 *         description: Test data generated successfully
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/GenerateTestDataResponse'
 *       500:
 *         description: Failed to generate test data
 *         content:
 *           application/json:
 *             schema:
 *               $ref: '#/components/schemas/ErrorResponse'
 */
testDataRouter.post('/generate-test-data', async (req: Request, res: Response) => {
  const { numberOfUsers = 5, accountsPerUser = 2, balanceMin = 1000, balanceMax = 10000 } = req.body;
  
  try {
    await generateTestData(numberOfUsers, accountsPerUser, { min: balanceMin, max: balanceMax });
    res.status(200).json({ 
      message: `Test data generated successfully: ${numberOfUsers} users with ${accountsPerUser} accounts each` 
    });
  } catch (error: any) {
    res.status(500).json({ 
      error: 'Failed to generate test data', 
      details: error.message 
    });
  }
});
