import js from "@eslint/js";
import globals from "globals";

export default [
  { ignores: [".venv/", "node_modules/"] },
  js.configs.recommended,
  {
    files: ["src/seqnum_dispenser/static/**/*.js"],
    languageOptions: { globals: globals.browser },
  },
  {
    files: ["web-tests/**/*.js", "eslint.config.js"],
    languageOptions: { globals: globals.node },
  },
];
