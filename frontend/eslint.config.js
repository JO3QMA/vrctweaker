import eslint from "@eslint/js";
import eslintConfigPrettier from "eslint-config-prettier";
import pluginVue from "eslint-plugin-vue";
import vueParser from "vue-eslint-parser";
import globals from "globals";
import tseslint from "typescript-eslint";

export default tseslint.config(
  {
    ignores: [
      "**/dist/**",
      "**/node_modules/**",
      "**/wailsjs/**",
      "**/storybook-static/**",
      "**/playwright-report/**",
      "**/test-results/**",
      "**/coverage/**",
      "**/src/auto-imports.d.ts",
      "**/src/components.d.ts",
      "**/*.local",
      "vite.config.js",
      "vite.config.d.ts",
      "vite-plugin-legal-md.js",
      "vite-plugin-legal-md.d.ts",
      "vite-element-plus.js",
      "vite-element-plus.d.ts",
    ],
  },
  {
    languageOptions: {
      globals: globals.browser,
    },
  },
  eslint.configs.recommended,
  {
    files: ["scripts/**/*.mjs"],
    languageOptions: {
      globals: globals.node,
    },
  },
  ...tseslint.configs.recommended,
  ...pluginVue.configs["flat/recommended"],
  {
    files: ["**/*.vue"],
    languageOptions: {
      parser: vueParser,
      parserOptions: {
        parser: tseslint.parser,
        extraFileExtensions: [".vue"],
      },
    },
  },
  eslintConfigPrettier,
  {
    rules: {
      "vue/multi-word-component-names": "off",
      "@typescript-eslint/no-explicit-any": "warn",
      "@typescript-eslint/no-unused-vars": [
        "warn",
        { argsIgnorePattern: "^_" },
      ],
      "no-restricted-imports": "off",
      "@typescript-eslint/no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              // `**/` matches zero or more directories, covering bare `wailsjs/**` too.
              // History: runtime `wailsjs/` import in PR #427 broke Vite/E2E (fixed in PR #432).
              group: ["**/wailsjs/**"],
              allowTypeImports: true,
              message:
                "Do not import generated `wailsjs/` at runtime (breaks Vite/E2E). Use `import type` and pass plain objects for Wails IPC.",
            },
          ],
        },
      ],
    },
  },
);
