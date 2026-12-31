import js from "@eslint/js";
import reactHooks from "eslint-plugin-react-hooks";
import globals from "globals";
import tseslint from "typescript-eslint";

export default tseslint.config(
  {
    ignores: ["dist/**", "bindings/**", "node_modules/**"],
  },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  {
    files: ["**/*.{ts,tsx}"],
    languageOptions: {
      ecmaVersion: 2022,
      globals: globals.browser,
    },
    plugins: {
      "react-hooks": reactHooks,
    },
    rules: {
      ...reactHooks.configs.recommended.rules,
    },
  },
  {
    files: ["src/shared/**/*.{ts,tsx}"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              group: [
                "@app/*",
                "@stores/*",
                "@features/*",
                "@bindings/*",
                "**/app/**",
                "**/stores/**",
                "**/features/**",
                "**/bindings/**",
                "../app/**",
                "../stores/**",
                "../features/**",
                "../bindings/**",
                "../../app/**",
                "../../stores/**",
                "../../features/**",
                "../../bindings/**",
              ],
              message:
                "shared/ must not import from app/, stores/, features/, or bindings/.",
            },
          ],
        },
      ],
    },
  },
  {
    files: ["src/app/**/*.{ts,tsx}"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              group: [
                "@bindings/*",
                "**/bindings/**",
                "../bindings/**",
                "../../bindings/**",
              ],
              message:
                "app/ components must not import Wails bindings directly; route IPC through stores/.",
            },
            {
              group: ["@features/*/*"],
              message:
                "Import features only through their public barrel (@features/<name>).",
            },
          ],
        },
      ],
    },
  },
  {
    files: ["src/features/**/*.{ts,tsx}"],
    ignores: ["src/features/*/components/**/*.{ts,tsx}"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              group: ["@features/*/*"],
              message:
                "Cross-feature imports must go only through @features/<name>.",
            },
          ],
        },
      ],
    },
  },
  {
    files: ["src/features/*/components/**/*.{ts,tsx}"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              group: [
                "@bindings/*",
                "**/bindings/**",
                "../bindings/**",
                "../../bindings/**",
                "../../../bindings/**",
                "../../../../bindings/**",
              ],
              message:
                "Feature components must not import Wails bindings directly; route IPC through stores/ or features/*/api/.",
            },
            {
              group: ["@features/*/*"],
              message:
                "Cross-feature imports must go only through @features/<name>.",
            },
          ],
        },
      ],
    },
  }
);
