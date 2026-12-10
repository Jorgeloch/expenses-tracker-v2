import nextVitals from 'eslint-config-next/core-web-vitals';
import nextTs from 'eslint-config-next/typescript';

const config = [
  ...nextVitals,
  ...nextTs,
  {
    ignores: [
      '.next/**',
      'node_modules/**',
      'playwright-report/**',
      'test-results/**',
      'next-env.d.ts',
      'src/shared/infrastructure/api/core-schema.d.ts',
    ],
  },
  {
    rules: {
      'react/no-danger': 'error',
      '@typescript-eslint/no-explicit-any': 'error',
    },
  },
  // Layering (plan 6.1): presentation never imports infrastructure; domain stays framework free.
  {
    files: ['src/features/*/presentation/**', 'src/shared/presentation/**'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              group: ['**/infrastructure/**'],
              message: 'Presentation gets use cases from shared/di.',
            },
          ],
        },
      ],
    },
  },
  {
    files: ['src/**/domain/**', 'src/features/*/application/**'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              group: ['**/infrastructure/**', '**/presentation/**'],
              message: 'Dependencies point inward.',
            },
          ],
          paths: ['react', 'react-dom', 'next', 'next-intl', 'next/navigation'],
        },
      ],
    },
  },
  {
    files: ['src/app/**', 'src/features/**', 'src/shared/**'],
    ignores: ['src/app/bff/**'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              group: ['@/server/**', '**/server/bff/**'],
              message: 'Server code only from bff routes and proxy.ts.',
            },
          ],
        },
      ],
    },
  },
];
export default config;
