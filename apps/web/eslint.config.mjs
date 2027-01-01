import { defineConfig, globalIgnores } from 'eslint/config';
import prettierConfig from 'eslint-config-prettier';
import tseslint from 'typescript-eslint';

export default defineConfig([
    globalIgnores(['build/**', '.react-router/**', 'app/lib/prisma/**']),
    ...tseslint.configs.recommended,
    prettierConfig,
]);
