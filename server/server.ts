import express from 'express';
import fs from 'fs';
import path from 'path';
type Request = express.Request;
type Response = express.Response;
import { DatabaseService } from './databaseService';
import { setupSwagger } from './swagger';
import { router } from './apiRoutes';
import { generateTestData } from './generateData';

const app = express();
const port = 3000;
const dbPath = './bank_bug_model.db';

// Delete existing database file if it exists
try {
  if (fs.existsSync(dbPath)) {
    fs.unlinkSync(dbPath);
    console.log('Existing database deleted.');
  }
} catch (error) {
  console.log('Could not delete existing database, continuing with existing file.');
}

const dbService = new DatabaseService(dbPath);

app.use(express.json());

(async () => {
  try {
    await dbService.initialize();
    const db = dbService.getDbInstance();

    // Generate test data if GENERATE_TEST_DATA environment variable is set
    if (process.env.GENERATE_TEST_DATA === 'true') {
      console.log('Generating fresh test data...');
      const numberOfUsers = parseInt(process.env.TEST_USERS || '5');
      const accountsPerUser = parseInt(process.env.TEST_ACCOUNTS || '2');
      const balanceMin = parseFloat(process.env.TEST_BALANCE_MIN || '1000');
      const balanceMax = parseFloat(process.env.TEST_BALANCE_MAX || '10000');
      
      await generateTestData(numberOfUsers, accountsPerUser, { min: balanceMin, max: balanceMax });
    }

    // Middleware to attach the database instance to each request
    app.use((req: Request, res: Response, next) => {
      (req as any).db = db;
      next();
    });

    // Setup Swagger documentation
    setupSwagger(app);

    // Mount API routes from the separate module
    app.use('/api', router);

    // Start the server
    app.listen(port, () => {
      console.log(`Server is running on http://localhost:${port}`);
      console.log(
        `Swagger docs available at http://localhost:${port}/api-docs`
      );
    });
  } catch (error) {
    console.error('Failed to start the server:', error);
    process.exit(1);
  }
})();
