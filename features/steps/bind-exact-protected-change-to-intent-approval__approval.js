const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const crypto = require('node:crypto');
const slug = 'bind-exact-protected-change-to-intent-approval';
const root = path.resolve(__dirname, '../..');
const cfg = '.kogen/project.yaml';
const original = 'version: 1\ncommands:\n  acceptance:\n    run: sh accept.sh\n    steps_dir: features/steps\nprotect:\n  - guard.cfg\n';
const replacement = original.replace('protect:\n  - guard.cfg', 'protect: []');
const b64 = s => Buffer.from(s).toString('base64');
const change = { path: cfg, before: b64(original), after: b64(replacement) };
const sidecar = '.kogen/intents/sample/protected-changes.json';
const digest = s => crypto.createHash('sha256').update(s).digest('hex');
const check = (actual, expected) => assert.deepStrictEqual(actual, expected);
let binary, buildDir;
function execute(cmd, args, cwd) {
  return cp.execFileSync(cmd, args, {cwd, encoding:'utf8', timeout:90000, stdio:['ignore','pipe','pipe']});
}
function driver(...args) {
  if (!binary) {
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'approval-tool-'));
    const out = path.join(buildDir, 'adapter');
    execute('go', ['build','-o',out,`./features/steps/${slug}__driver`], root);
    binary = out;
  }
  return execute(binary,args,root);
}
process.on('exit', () => { if (buildDir) fs.rmSync(buildDir,{recursive:true,force:true}); });
function fixture(mode, run) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(),'exact-'));
  const repo = path.join(tmp,'base'), candidate = path.join(tmp,'candidate');
  const put = (dir,p,s) => {const f = path.join(dir,p); fs.mkdirSync(path.dirname(f),{recursive:true}); fs.writeFileSync(f,s);};
  const git = (...args) => execute('git',['-c','user.name=Fixture','-c','user.email=f@example.invalid','-c','commit.gpgsign=false','-c','core.hooksPath=/dev/null',...args],repo).trim();
  try {
    put(repo,cfg,original);
    put(repo,'.kogen/intents/sample/intent.md','# Sample\n\nSlug: sample\nAcceptance:\n- .kogen/intents/sample/acceptance.feature\n\n## Source comparison\n- Addressed: replace config.\n');
    put(repo,'.kogen/intents/sample/acceptance.feature','Feature: Sample\n');
    put(repo,'guard.cfg','guard\n');
    git('init','-q');
    git('add','.'); git('commit','-qm','base');
    const row = {...change};
    if (mode === 'dot path') row.path = '.kogen/./project.yaml';
    if (mode === 'symlink alias') {row.path = 'guard.cfg'; fs.unlinkSync(path.join(repo,row.path)); fs.symlinkSync(cfg,path.join(repo,row.path));}
    if (mode === 'wrong before') row.before = b64(original+' ');
    const proposal = JSON.stringify(mode === 'duplicate path' ? [row,row] : [row])+'\n';
    if (!mode.startsWith('ordinary')) put(repo,sidecar,proposal);
    return run({repo,candidate,git,put,proposal,call:(action,...args)=>driver(action,repo,'sample',...args)});
  } finally {fs.rmSync(tmp,{recursive:true,force:true});}
}
function cardObservation(raw, checkout) {
  return {rows:JSON.parse(raw), checkout};
}
function signedObservation(record, outcome) {
  return {marker:record.protected_diff_sha256 ?? null, outcome:outcome.trimEnd()};
}
if (require.main === module) {
  const bad = process.argv[2] === 'bad';
  const results = [
    [cardObservation(JSON.stringify([{...change, after:bad?change.before:change.after}]),original),{rows:[change],checkout:original}],
    [signedObservation({protected_diff_sha256:bad?'other':'p'},'accepts\n'),{marker:'p',outcome:'accepts'}],
    [signedObservation({},bad?'accepts':'refuses'),{marker:null,outcome:'refuses'}],
  ];
  for (const [actual,expected] of results) {
    try {check(actual,expected);console.log('accepted');} catch(e) {if (!(e instanceof assert.AssertionError)) throw e; console.log('rejected');process.exitCode=1;}
  }
} else {
  const {Then} = require('@cucumber/cucumber');
  Then(`${slug}: the card returns the proposed path and exact before and after bytes from the original checkout`,{timeout:115000},function() {
    fixture('card',({repo,call}) => check(cardObservation(call('card'),fs.readFileSync(path.join(repo,cfg),'utf8')),{rows:[change],checkout:original}));
  });
  Then(`${slug}: card preparation refuses {string}`,{timeout:115000},function(mode) {
    fixture(mode,({call}) => check(call('card').trimEnd(),'refuses'));
  });
  Then(`${slug}: the approval adapter reports {string} for {string}`,{timeout:115000},function(expected,mode) {
    fixture(mode,({repo,candidate,git,put,proposal,call})=>{
      const ordinary = mode.startsWith('ordinary'), legacy = ordinary || mode === 'old record with proposal';
      if (ordinary) check(call('card').trimEnd(),'absent');
      call('sign',git('rev-parse','HEAD'),legacy?'legacy':'exact');
      const record = JSON.parse(fs.readFileSync(path.join(repo,'.kogen/local/approvals/sample.json'),'utf8'));
      fs.cpSync(repo,candidate,{recursive:true,filter:f=>!['.git','local'].includes(path.basename(f))});
      if (!ordinary) put(candidate,cfg,replacement);
      if (mode === 'damaged receipt') put(repo,'.kogen/local/provenance/sample/current.json','{}');
      if (mode === 'wrong signed hash') put(repo,'.kogen/local/approvals/sample.json',JSON.stringify({...record,sha256:'0'.repeat(64)}));
      if (mode === 'changed HEAD') git('commit','--allow-empty','-qm','different base');
      if (mode === 'changed original') put(repo,cfg,original+'\n');
      if (mode === 'substituted candidate bytes') put(candidate,cfg,replacement+'\n');
      if (mode === 'candidate path alias') {put(candidate,'other',replacement);fs.unlinkSync(path.join(candidate,cfg));fs.symlinkSync('../other',path.join(candidate,cfg));}
      if (mode === 'substituted proposal') {
        const swap = JSON.stringify([{...change,after:b64(replacement+'\n')}]);
        put(repo,sidecar,swap);put(candidate,sidecar,swap);put(candidate,cfg,replacement+'\n');
      }
      if (['ordinary changed guard','another original guard'].includes(mode)) put(candidate,'guard.cfg','changed\n');
      check(signedObservation(record,call('check',candidate)),{marker:legacy?null:digest(proposal),outcome:expected});
    });
  });
}
