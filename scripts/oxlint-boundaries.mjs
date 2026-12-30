import path from 'node:path';

const src = path.resolve(import.meta.dirname, '../src');
const retired = new Set([
  'pages',
  'modules',
  'services',
  'components',
  'hooks',
  'lib',
  'libs',
]);
const wrappers = new Set([
  'TSAsExpression',
  'TSSatisfiesExpression',
  'TSTypeAssertion',
  'TSNonNullExpression',
]);

function unwrap(node) {
  while (wrappers.has(node?.type)) node = node.expression;
  return node;
}

function create(context) {
  const file = path.relative(src, context.filename);
  const [layer, feature] = file.split(path.sep);
  const composesFeatures = layer === 'app' || layer === 'layouts';
  const api =
    file.split(path.sep).includes('apis') ||
    /(?:^|-)api\.[cm]?[jt]sx?$/.test(path.basename(file));

  function violation(value) {
    const specifier = value.replaceAll('\\', '/').split(/[?#]/, 1)[0];
    if (
      [
        'next/app',
        'next/router',
        'next/document',
        'next/head',
        'next-seo/pages',
      ].includes(specifier)
    ) {
      return 'Use App Router navigation, layouts and metadata.';
    }
    if (api && /^react(?:-dom)?(?:\/|$)/.test(specifier)) {
      return 'Keep React out of API helpers.';
    }
    let resolved;
    if (specifier.startsWith('@/')) {
      resolved = path.join(src, specifier.slice(2));
    } else if (specifier.startsWith('.') || path.isAbsolute(specifier)) {
      resolved = path.resolve(path.dirname(context.filename), specifier);
    } else return;

    const [target, name, ...rest] = path
      .relative(src, resolved)
      .split(path.sep);
    if (retired.has(target))
      return 'Import features from src/features and shared code from src/common.';
    if (!composesFeatures && ['layouts', 'app'].includes(target)) {
      return 'Only app and layouts can import the application layer.';
    }
    if (target === 'server' && layer !== 'app' && layer !== 'server') {
      return 'Import server code only in app or server modules.';
    }
    if (target !== 'features') return;
    if (!composesFeatures && layer !== 'features') {
      return 'Shared code cannot import features.';
    }
    if (!name || name === 'index' || name.includes('.')) {
      return 'Import a specific feature via @/features/<name>.';
    }
    if (layer === 'features' && feature === name) {
      if (
        !specifier.startsWith('.') ||
        !rest.length ||
        /^index(?:\.[cm]?[jt]sx?)?$/.test(rest.join('/'))
      ) {
        return 'Use a relative path to the internal file within this feature.';
      }
      return;
    }
    if (value !== `@/features/${name}`) {
      return `Import this feature via @/features/${name}.`;
    }
  }

  function check(expression) {
    const node = unwrap(expression);
    const value =
      node?.type === 'TemplateLiteral' && !node.expressions.length
        ? node.quasis[0].value.cooked
        : node?.value;
    if (typeof value !== 'string') return;
    const message = violation(value);
    if (message) context.report({ node, message });
  }

  return {
    Program(node) {
      if (retired.has(layer)) {
        context.report({
          node,
          message:
            'Move routes to src/app, features to src/features and shared code to src/common.',
        });
      }
    },
    'ImportDeclaration, ExportAllDeclaration, ExportNamedDeclaration, ImportExpression, TSImportType'(
      node,
    ) {
      check(node.source);
    },
    TSExternalModuleReference(node) {
      check(node.expression);
    },
    CallExpression(node) {
      const callee = unwrap(node.callee);
      if (callee.type !== 'Identifier' || callee.name !== 'require') return;
      const scope = context.sourceCode.getScope(callee);
      const reference = scope.references.find(
        (ref) => ref.identifier === callee,
      );
      if (!reference?.resolved?.defs.length) check(node.arguments[0]);
    },
  };
}

const plugin = {
  meta: { name: 'blog' },
  rules: { 'import-boundaries': { create } },
};

export default plugin;
