import swaggerJsdoc from 'swagger-jsdoc';
import swaggerUi from 'swagger-ui-express';
import express from 'express';
type Express = express.Express;

const options = {
  definition: {
    openapi: '3.0.0',
    info: {
      title: 'Bank Vulnerability Model API',
      version: '1.0.0',
      description:
        'API for simulating a bank transaction bug to demonstrate a logical vulnerability.',
    },
    servers: [
      {
        url: 'http://localhost:3000',
        description: 'Local development server',
      },
    ],
  },
  apis: ['./apiRoutes.ts', './routes/*.ts'], // Path to the API routes files
};

const swaggerSpec = swaggerJsdoc(options);

export const setupSwagger = (app: Express) => {
  app.use('/api-docs', swaggerUi.serve, swaggerUi.setup(swaggerSpec));
};
