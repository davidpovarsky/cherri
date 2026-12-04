import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import {createHash} from 'node:crypto';
import {readFileSync, realpathSync} from 'node:fs';
import {mkdtemp, rm, writeFile} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {resolve} from 'node:path';
import {createRequire} from 'node:module';
import {pathToFileURL} from 'node:url';

const root = '/workspace/scratch/829c3c5d0c51/preview-shortcut-supplementary';
const output = '/workspace/scratch/829c3c5d0c51/cherri-native-control-mode-evidence';
const require = createRequire(resolve(root, 'package.json'));
const {createServer} = await import(pathToFileURL(require.resolve('vite')).href);
const {chromium} = await import(pathToFileURL(require.resolve('playwright')).href);
const sourceTree = execFileSync('git', ['rev-parse', 'HEAD^{tree}'], {cwd: root, encoding: 'utf8'}).trim();
assert.equal(sourceTree, 'db10f551575cb561b55ff55694c88ffdc8bfccd5');
assert.equal(execFileSync('git', ['status', '--porcelain'], {cwd: root, encoding: 'utf8'}), '');
const paths = execFileSync('git', ['ls-files', '-z'], {cwd: root, encoding: 'utf8'}).split('\0').filter(Boolean);
const hashes = () => Object.fromEntries(paths.map(path => [path, createHash('sha256').update(readFileSync(resolve(root, path))).digest('hex')]));
const inputsBefore = hashes();
const cacheDir = await mkdtemp(resolve(tmpdir(), 'preview-boolean-proof-'));
const server = await createServer({
    root, cacheDir, configFile: false, logLevel: 'error',
    resolve: {alias: {'~': resolve(root, 'src')}},
    server: {host: '127.0.0.1', port: 0, fs: {allow: [root, realpathSync(resolve(root, 'node_modules')), cacheDir]}},
});
server.middlewares.use((req, res, next) => {
    if (req.url !== '/') return next();
    res.setHeader('Content-Type', 'text/html');
    res.end('<!doctype html><html><body><div id="shortcut-preview"></div></body></html>');
});
const result = {schema: 'cherri-boolean-mode-web-probe/1', sourceCommit: 'd6b4dae19ce7ec5c9bddf2f55beab3196d5ec5d0', sourceTree, startedAt: new Date().toISOString(), inputsBefore, cases: [], status: 'INCOMPLETE'};
let browser;
try {
    await server.listen();
    browser = await chromium.launch({headless: true, executablePath: '/usr/bin/chromium'});
    result.browserVersion = browser.version();
    const page = await browser.newPage();
    await page.goto(`http://127.0.0.1:${server.httpServer.address().port}/`);
    result.cases = await page.evaluate(async () => {
        const {ShortcutPreview} = await import('/src/main.ts');
        const instance = new ShortcutPreview({selector: '#shortcut-preview', data: {WFWorkflowActions: []}, header: true, meta: false, variables: false});
        return [true, false, 0, 1, 2].map(mode => {
            const actions = [{WFWorkflowActionIdentifier: 'is.workflow.actions.conditional', WFWorkflowActionParameters: {WFControlFlowMode: mode, GroupingIdentifier: 'synthetic-boolean-title', WFCondition: 100}}, {WFWorkflowActionIdentifier: 'is.workflow.actions.nothing', WFWorkflowActionParameters: {}}];
            const original = JSON.stringify(actions);
            instance.load({WFWorkflowActions: actions});
            const cards = [...document.querySelectorAll('#shortcut-preview .card')];
            return {mode, modeType: typeof mode, title: cards[0]?.querySelector('.sp-action-title')?.textContent, cardCount: cards.length, indices: cards.map(card => card.getAttribute('data-action-index')), diagnosticCodes: instance.diagnostics.map(d => d.code), rawActionsPreserved: JSON.stringify(actions) === original};
        });
    });
    assert.deepEqual(result.cases.map(row => row.title), ['If', 'If', 'If', 'Otherwise', 'End If']);
    for (const row of result.cases) {
        assert.equal(row.cardCount, 2);
        assert.deepEqual(row.indices, ['0', '1']);
        assert.equal(row.rawActionsPreserved, true);
        if (row.modeType === 'boolean') assert.ok(row.diagnosticCodes.includes('invalid-control-flow-mode'));
    }
    result.status = 'PASS_ACTUAL_WEB_RENDER_CONTRACT';
} catch (error) {
    result.status = 'FAIL';
    result.error = error.stack;
    process.exitCode = 1;
} finally {
    if (browser) await browser.close();
    await server.close();
    await rm(cacheDir, {recursive: true, force: true});
    result.inputsAfter = hashes();
    result.sourceBytesPreserved = JSON.stringify(result.inputsBefore) === JSON.stringify(result.inputsAfter);
    if (!result.sourceBytesPreserved) { result.status = 'FAIL_SOURCE_MUTATED'; process.exitCode = 1; }
    result.finishedAt = new Date().toISOString();
    await writeFile(resolve(output, 'web-render.original.json'), JSON.stringify(result, null, 2) + '\n');
    console.log(JSON.stringify({status: result.status, cases: result.cases, sourceBytesPreserved: result.sourceBytesPreserved, inputCount: paths.length}));
}
