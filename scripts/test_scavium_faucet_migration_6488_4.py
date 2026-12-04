#!/usr/bin/env python3
"""Focal migration test: runs the actual embedded VPS migration script with local fake service/RPC commands."""
import os
import re
import sqlite3
import subprocess
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).with_name('migrate-scavium-faucet-phase30.sh')


def executable(path, body):
    path.write_text('#!/bin/sh\n' + body + '\n')
    path.chmod(0o755)


class MigrationActivationRollbackTests(unittest.TestCase):
    def run_case(self, scenario):
        with tempfile.TemporaryDirectory(prefix='scavium-6488-4-') as name:
            root = Path(name)
            bin_path = root / 'fakebin'
            bin_path.mkdir()
            app = root / 'app'
            (app / 'bin').mkdir(parents=True)
            db = root / 'db.sqlite'
            env_file = root / 'faucet.env'
            stage = root / 'stage'
            stage.mkdir(mode=0o700)
            backups = root / 'backups'
            backups.mkdir()
            old = app / 'bin' / 'scavium-faucet'
            new = stage / 'scavium-faucet'
            executable(old, 'echo OLD-VERSION')
            executable(new, 'echo NEW-VERSION')
            old_bytes = old.read_bytes()
            env_file.write_text('SCAVIUM_FAUCET_ADMIN_TOKEN=\nSCAVIUM_FAUCET_DRY_RUN=false\n')
            initial_env = env_file.read_bytes()
            nginx_file = root / 'nginx.conf'
            nginx_file.write_text('old-nginx-config\n')
            (stage / 'example.env').write_text('SCAVIUM_FAUCET_ADMIN_TOKEN=\nSCAVIUM_FAUCET_NEW_OPTION=yes\n')
            (stage / 'example.nginx').write_text('new-nginx-config\n')
            conn = sqlite3.connect(db)
            conn.execute('CREATE TABLE evidence (id INTEGER PRIMARY KEY, label TEXT)')
            conn.execute('INSERT INTO evidence(label) VALUES ("keep")')
            conn.commit()
            conn.close()
            executable(bin_path / 'systemctl', '''
case "$1" in
  show)
    case "$*" in
      *"-p User"*) echo "scavium-faucet" ;;
      *"-p Environment"*) echo "HOME=$TEST_SIGNER_HOME" ;;
    esac
    exit 0 ;;
  stop)
    if [ "$SCENARIO" = smoke_fail_initially_inactive ] || [ "$SCENARIO" = success_initially_inactive ]; then
      rm -f "$TEST_STATE_DIR/activated"
      touch "$TEST_STATE_DIR/stopped"
    fi
    exit 0 ;;
  restart)
    if [ "$SCENARIO" = smoke_fail_initially_inactive ] || [ "$SCENARIO" = success_initially_inactive ]; then
      touch "$TEST_STATE_DIR/activated"
    fi
    if [ "$SCENARIO" = restart_fail_once ] && [ ! -f "$TEST_STATE_DIR/restartfailed" ]; then
      touch "$TEST_STATE_DIR/restartfailed"
      exit 1
    fi
    if [ "$SCENARIO" = inactive_once ] && [ ! -f "$TEST_STATE_DIR/inactivefailed" ]; then
      touch "$TEST_STATE_DIR/inactivefailed"
      exit 0
    fi
    exit 0 ;;
  is-active)
    if [ "$SCENARIO" = smoke_fail_initially_inactive ] || [ "$SCENARIO" = success_initially_inactive ]; then
      [ -f "$TEST_STATE_DIR/activated" ] || exit 3
    fi
    if [ "$SCENARIO" = startup_exits ] && [ -f "$TEST_STATE_DIR/backend_checked" ] && [ ! -f "$TEST_STATE_DIR/exit_checked" ]; then
      touch "$TEST_STATE_DIR/exit_checked"
      exit 3
    fi
    if [ "$SCENARIO" = inactive_once ] && [ -f "$TEST_STATE_DIR/inactivefailed" ] && [ ! -f "$TEST_STATE_DIR/inactivechecked" ]; then
      touch "$TEST_STATE_DIR/inactivechecked"
      exit 3
    fi
    exit 0 ;;
  reload)
    if [ "$SCENARIO" = nginx_reload_fail ] && [ ! -f "$TEST_STATE_DIR/reloadfailed" ]; then
      touch "$TEST_STATE_DIR/reloadfailed"
      exit 1
    fi
    exit 0 ;;
esac
exit 0
''')
            executable(bin_path / 'curl', '''
case "$*" in
  *"127.0.0.1:18080/health"*)
    if [ "$SCENARIO" = slow_start ]; then
      n=0
      if [ -f "$TEST_STATE_DIR/probes" ]; then n=$(cat "$TEST_STATE_DIR/probes"); fi
      n=$((n + 1))
      echo "$n" > "$TEST_STATE_DIR/probes"
      if [ "$n" -le 2 ]; then exit 7; fi
    fi
    if [ "$SCENARIO" = startup_timeout ]; then exit 7; fi
    if [ "$SCENARIO" = startup_exits ]; then
      touch "$TEST_STATE_DIR/backend_checked"
      exit 7
    fi
    ;;
  *"/ready"*) if [ "$SCENARIO" = smoke_fail ] || [ "$SCENARIO" = smoke_fail_initially_inactive ]; then exit 22; fi ;;
esac
exit 0
''')
            executable(bin_path / 'journalctl', 'exit 0')
            # Remote script requires root; isolate the privilege check in the sandbox.
            executable(bin_path / 'id', 'if [ "$1" = -u ]; then echo 0; else /usr/bin/id "$@"; fi')
            executable(bin_path / 'nginx', 'exit 0')
            executable(bin_path / 'runuser', '''
if [ "$1" != "-u" ] || [ "$2" != "scavium-faucet" ] || [ "$3" != "--" ]; then exit 31; fi
shift 3
"$@"
''')
            # sqlite3 CLI is absent in this sandbox: implement the exact .backup behavior using libsqlite.
            sqlite_fake = '''#!/usr/bin/env python3
import sqlite3, sys, re
match=re.fullmatch(r"\\.backup '(.+)'", sys.argv[2])
if match is None: sys.exit(2)
source=sqlite3.connect(sys.argv[1]); dest=sqlite3.connect(match.group(1))
source.backup(dest); dest.close(); source.close()
'''
            (bin_path / 'sqlite3').write_text(sqlite_fake)
            (bin_path / 'sqlite3').chmod(0o755)

            content = SCRIPT.read_text()
            match = re.search(r"REMOTE_SCRIPT=\$\(cat <<'REMOTE'\n(.*?)\nREMOTE\n\)", content, re.S)
            self.assertIsNotNone(match, 'must test embedded production remote script')
            remote = match.group(1)
            mapping = {
                'SERVICE_NAME': 'scavium-faucet',
                'APP_PATH': str(app),
                'RELEASE_PATH': str(app / 'releases' / 'release'),
                'CURRENT_PATH': str(app / 'current'),
                'REMOTE_BINARY': str(app / 'releases' / 'release' / 'scavium-faucet'),
                'LEGACY_BINARY_PATH': str(old),
                'REMOTE_STAGED_BINARY': str(new),
                'REMOTE_DB_PATH': str(db),
                'REMOTE_ENV_FILE': str(env_file),
                'REMOTE_BACKUP_DIR': str(backups),
                'REMOTE_BACKUP_ID': '6488.4-pre',
                'REMOTE_BACKUP_BUNDLE': str(backups / 'verified-backup.tar.gz'),
                'SMOKE_BASE_URL': 'https://test.example.invalid',
                'SMOKE_ADMIN_CHECKS': 'no',
                'POST_ACTIVATION_SLEEP': '0',
                'STARTUP_READY_TIMEOUT_SECONDS': '5',
                'KEEP_FAILED_RELEASE': 'yes',
                'REMOTE_STAGE_DIR': str(stage),
                'FAILURE_JOURNAL_LINES': '1',
                'SMOKE_TIMEOUT_SECONDS': '1',
                'SMOKE_ADMIN_TIMEOUT_SECONDS': '1',
                'SMOKE_RETRIES': '0',
                'CONFIG_AUDIT': 'no',
                'REMOTE_STAGED_ENV_EXAMPLE': str(stage / 'example.env'),
                'REMOTE_STAGED_NGINX_TEMPLATE': str(stage / 'example.nginx'),
                'REMOTE_NGINX_SITE': str(root / 'nginx.conf'),
                'CONFIG_CANDIDATES': 'yes' if scenario == 'nginx_reload_fail' else 'no',
                'APPLY_ENV_CANDIDATE': 'yes' if scenario == 'nginx_reload_fail' else 'no',
                'APPLY_NGINX_CANDIDATE': 'yes' if scenario == 'nginx_reload_fail' else 'no',
                'PHASE30_ENV_KEYS': 'SCAVIUM_FAUCET_WALLET_ALLOWED_ORIGINS',
            }
            for k, v in mapping.items():
                remote = remote.replace('__' + k + '__', v)
            self.assertNotIn('__', remote)
            script = root / 'remote-migration.sh'
            script.write_text('#!/usr/bin/env bash\n' + remote + '\n')
            env = dict(os.environ)
            env.update(SCENARIO=scenario, TEST_STATE_DIR=str(root), TEST_SIGNER_HOME=('/nonexistent' if scenario == 'missing_signer_home' else str(root)), PATH=str(bin_path) + ':' + env.get('PATH', ''))
            result = subprocess.run(['bash', str(script)], env=env, text=True, capture_output=True, timeout=30)
            if scenario == 'missing_signer_home':
                self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertIn('live signer lock HOME is missing', result.stderr)
                self.assertFalse((backups / 'verified-backup.tar.gz').exists())
                self.assertEqual(old.read_bytes(), old_bytes)
                return
            self.assertTrue((backups / 'verified-backup.tar.gz').exists(), result.stdout + result.stderr)
            check_dir = root / 'backup-check'
            check_dir.mkdir()
            subprocess.run(['tar', 'xzf', str(backups / 'verified-backup.tar.gz'), '-C', str(check_dir)], check=True)
            self.assertEqual(sqlite3.connect(check_dir / 'db' / 'scavium-faucet.db').execute('SELECT label FROM evidence').fetchone()[0], 'keep')
            self.assertEqual(sqlite3.connect(db).execute('SELECT label FROM evidence').fetchall(), sqlite3.connect(check_dir / 'db' / 'scavium-faucet.db').execute('SELECT label FROM evidence').fetchall())
            if scenario in ('success', 'slow_start', 'success_initially_inactive'):
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertIn('NEW-VERSION', old.read_text())
                self.assertIn('[migrate] migration completed', result.stdout)
                self.assertIn('local /health ready', result.stdout)
            else:
                self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertEqual(old.read_bytes(), old_bytes, result.stdout + result.stderr)
                if scenario == 'smoke_fail_initially_inactive':
                    self.assertIn('service remains stopped (pre-deploy state)', result.stderr)
                    self.assertTrue((root / 'stopped').exists())
                    self.assertFalse((root / 'activated').exists())
                elif scenario != 'nginx_reload_fail':
                    self.assertIn('rollback: prior executable restored; service active', result.stderr)
                else:
                    self.assertEqual(nginx_file.read_text(), 'old-nginx-config\n')
                    self.assertEqual(env_file.read_bytes(), initial_env)
                self.assertIn('SQLite has NOT been rolled back automatically', result.stderr)

    def test_missing_live_signer_home_rejected_before_backup_or_activation_6488_7(self):
        self.run_case('missing_signer_home')

    def test_successful_activation(self):
        self.run_case('success')

    def test_previously_stopped_service_can_be_deployed(self):
        self.run_case('success_initially_inactive')

    def test_failed_upgrade_does_not_restart_previously_stopped_worker(self):
        self.run_case('smoke_fail_initially_inactive')

    def test_slow_start_warms_up_before_public_smoke(self):
        self.run_case('slow_start')

    def test_startup_timeout_restores_previous_binary(self):
        self.run_case('startup_timeout')

    def test_process_exit_during_warmup_rolls_back(self):
        self.run_case('startup_exits')

    def test_restart_failure_rolls_back(self):
        self.run_case('restart_fail_once')

    def test_is_active_failure_rolls_back(self):
        self.run_case('inactive_once')

    def test_smoke_failure_rolls_back(self):
        self.run_case('smoke_fail')

    def test_failed_nginx_reload_restores_both_candidates(self):
        self.run_case('nginx_reload_fail')


if __name__ == '__main__':
    unittest.main()
