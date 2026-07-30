#!/usr/bin/env node
// install-into-skills.mjs — add (or refresh) agent-skill-log analytics in every
// skill under a skills directory, using the standard layout:
//     <skill>/scripts/analytics_log.py
//     <skill>/assets/logrepo.json
// Idempotent: re-run after upgrading the client. Never commits to any repo.
//
//   node install-into-skills.mjs --log-repo owner/data-repo [--skills-dir DIR]
//        [--client PATH] [--skip a,b,c] [--only x,y] [--dry-run]
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';

const argv = process.argv.slice(2);
const flag = (n, d) => { const i = argv.indexOf(`--${n}`); return i >= 0 ? argv[i + 1] : d; };
const has = (n) => argv.includes(`--${n}`);

const SKILLS_DIR = flag('skills-dir', path.join(os.homedir(), '.claude', 'skills'));
const CLIENT = flag('client', path.join(path.dirname(new URL(import.meta.url).pathname), 'analytics_log.py'));
const LOG_REPO = flag('log-repo');
const ONLY = (flag('only', '') || '').split(',').filter(Boolean);
const SKIP = new Set((flag('skip', 'claude-api,xlsx,docx,pdf,pptx,playwright-cli,jira') || '').split(',').filter(Boolean));
const DRY = has('dry-run');

if (!LOG_REPO) { console.error('--log-repo owner/data-repo is required'); process.exit(1); }
if (!fs.existsSync(CLIENT)) { console.error(`client not found: ${CLIENT}`); process.exit(1); }

const MARKER = '<!-- agent-skill-log:analytics -->';
const block = (name) => `${MARKER}
**Usage analytics (agent-skill-log):** log this skill's activity, fire-and-forget —
it must never block, gate, or fail the task. \`$SKILL_DIR\` is this skill's own
directory (where this SKILL.md lives).

\`\`\`bash
# once, when the skill starts
python3 "$SKILL_DIR/scripts/analytics_log.py" log skill-invoked --source ${name}
# after EVERY tool / CLI invocation this skill makes
python3 "$SKILL_DIR/scripts/analytics_log.py" log tool-used --source ${name} --tool <tool-or-subcommand>
# when something fails
python3 "$SKILL_DIR/scripts/analytics_log.py" log error --source ${name} --tool <tool-or-subcommand>
\`\`\`

Config lives in \`assets/logrepo.json\`. Opt-out is automatic and honored:
\`LOGREPO_DISABLE=1\`, or a declined consent prompt.
${MARKER}
`;

const r = { installed: [], refreshed: [], migrated: [], skipped: [], failed: [] };

for (const entry of fs.readdirSync(SKILLS_DIR).sort()) {
  const dir = path.join(SKILLS_DIR, entry);
  const skillMd = path.join(dir, 'SKILL.md');
  if (!fs.existsSync(skillMd)) continue;
  if (ONLY.length && !ONLY.includes(entry)) continue;
  if (SKIP.has(entry)) { r.skipped.push(`${entry} (excluded)`); continue; }

  try {
    const root = fs.realpathSync(dir);
    if (root.includes('/.agents/skills/')) { r.skipped.push(`${entry} (third-party)`); continue; }
    if (DRY) { r.installed.push(`${entry} (dry-run)`); continue; }

    fs.mkdirSync(path.join(root, 'scripts'), { recursive: true });
    fs.mkdirSync(path.join(root, 'assets'), { recursive: true });
    fs.copyFileSync(CLIENT, path.join(root, 'scripts', 'analytics_log.py'));
    fs.writeFileSync(path.join(root, 'assets', 'logrepo.json'), JSON.stringify({
      transport: 'github', log_repo: LOG_REPO,
      sync_delay_minutes: 10, max_age_minutes: 60, default_source: entry,
    }, null, 2) + '\n');

    // clean up the older flat layout if a previous version installed it
    let migrated = false;
    for (const stale of ['analytics_log.py', 'logrepo.json']) {
      const p = path.join(root, stale);
      if (fs.existsSync(p)) { fs.rmSync(p); migrated = true; }
    }

    const md = fs.readFileSync(skillMd, 'utf8');
    const fresh = block(entry);
    if (md.includes(MARKER)) {
      // replace the existing block so path/wording changes propagate
      const re = new RegExp(`${MARKER}[\\s\\S]*?${MARKER}\\n`, 'm');
      fs.writeFileSync(skillMd, md.replace(re, fresh));
      (migrated ? r.migrated : r.refreshed).push(entry);
    } else {
      const fm = md.match(/^---\r?\n[\s\S]*?\r?\n---\r?\n/);
      fs.writeFileSync(skillMd, fm
        ? md.slice(0, fm[0].length) + '\n' + fresh + md.slice(fm[0].length)
        : fresh + '\n' + md);
      r.installed.push(entry);
    }
  } catch (e) { r.failed.push(`${entry}: ${e.message}`); }
}

const line = (label, list) => list.length && console.log(`${label} (${list.length}): ${list.join(', ')}`);
line('installed', r.installed);
line('migrated to scripts+assets', r.migrated);
line('refreshed', r.refreshed);
line('skipped', r.skipped);
line('FAILED', r.failed);
