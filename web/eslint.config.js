import js from '@eslint/js'
import reactHooks from 'eslint-plugin-react-hooks'
import tseslint from 'typescript-eslint'

const rawHTML = {
  selector: "JSXAttribute[name.name='dangerouslySetInnerHTML']",
  message: 'Raw HTML is never used: it opens the door to script injection.',
}
// Words that a person would read. The name of the site is the same everywhere.
const translated = "Use t('…'), so that it also exists in Italian."
const untranslated = [
  { selector: 'JSXText[value=/[A-Za-z]{2}/]', message: translated },
  { selector: 'JSXAttribute[name.name=/^(alt|aria-label|error|hint|label|legend|placeholder|title)$/] > Literal[value=/^(?!Matchy$).*[A-Za-z]{2}/]', message: translated },
  { selector: ":not(CallExpression[callee.name=/^(t|rich)$/]) > Literal[value=/^[A-Z][a-z’']* .*[a-z]/]", message: translated },
  { selector: 'JSXExpressionContainer > TemplateLiteral > TemplateElement[value.raw=/^[A-Z][a-z]+ /]', message: translated },
]

export default tseslint.config(
  { ignores: ['dist'] },
  js.configs.recommended,
  tseslint.configs.recommended,
  reactHooks.configs.flat.recommended,
  {
    rules: {
      'no-console': 'error',
      'no-restricted-syntax': ['error', rawHTML],
    },
  },
  {
    files: ['src/**/*.{ts,tsx}'],
    // The page of the design system exists only for us.
    ignores: ['src/**/*.test.*', 'src/i18n/**', 'src/pages/Design.tsx'],
    rules: { 'no-restricted-syntax': ['error', rawHTML, ...untranslated] },
  },
)
