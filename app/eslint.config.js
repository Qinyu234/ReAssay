import tseslint from 'typescript-eslint';

export default tseslint.config(
  { ignores: ['dist', 'node_modules'] },
  ...tseslint.configs.recommended,
  {
    files: ['src/**/*.{ts,tsx}'],
    rules: {
      'no-console': 'error',
      'no-empty': ['error', { allowEmptyCatch: false }],
      'no-restricted-syntax': [
        'error',
        { selector: "CallExpression[callee.property.name='toMatchSnapshot']", message: 'Snapshot-only tests are not allowed.' },
        { selector: "CallExpression[callee.property.name='toMatchInlineSnapshot']", message: 'Snapshot-only tests are not allowed.' },
        { selector: "CallExpression[callee.property.name='toHaveScreenshot']", message: 'Snapshot-only tests are not allowed.' },
      ],
      '@typescript-eslint/no-unused-vars': [
        'error',
        { argsIgnorePattern: '^_', varsIgnorePattern: '^_', caughtErrorsIgnorePattern: '^_' },
      ],
    },
  },
);
