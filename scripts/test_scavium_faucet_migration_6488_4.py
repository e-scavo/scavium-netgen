#!/usr/bin/env python3
"""Focal migration test: runs the actual embedded VPS migration script with local fake service/RPC commands."""
import os
import hashlib
import re
from contextlib import closing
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
            if scenario == 'authenticated_admin_success':
                env_file.write_text('SCAVIUM_FAUCET_ADMIN_TOKEN=test-token\nSCAVIUM_FAUCET_DRY_RUN=false\n')
            initial_env = env_file.read_bytes()
            nginx_file = root / 'nginx.conf'
            nginx_file.write_text('old-nginx-config\n')
            (stage / 'example.env').write_text('SCAVIUM_FAUCET_ADMIN_TOKEN=\nSCAVIUM_FAUCET_NEW_OPTION=yes\n')
            (stage / 'example.nginx').write_text('new-nginx-config\n')
            # 6513: mimic the deployed verifier executable; its full HTTP/JSON
            # contract is tested separately in test_phase30_public_payment_6513.
            (stage / 'verify-phase30-public-payment-6513.py').write_text('''import os, sys
args = sys.argv[1:]
for key in ('--base-url', '--claim-id', '--expected-recipient', '--expected-tx-hash',
            '--expected-amount-wei', '--expected-chain-id'):
    if key not in args or args.index(key) + 1 >= len(args): sys.exit(8)
if os.environ.get('SCENARIO') == 'historical_payment_mismatch': sys.exit(9)
print('HISTORICAL-PAYMENT-PASS')
''')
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
  *"/static/faucet.js"*)
    if [ "$SCENARIO" = public_web_unavailable ]; then exit 22; fi
    last=""
    output=""
    for arg in "$@"; do
      if [ "$last" = '-o' ]; then output="$arg"; break; fi
      last="$arg"
    done
    [ -n "$output" ] || exit 77
    if [ "$SCENARIO" = public_web_mismatch ]; then
      printf 'STALE-PUBLIC-JS\n' > "$output"
    else
      printf 'FAKE-PUBLIC-WEB\n' > "$output"
    fi
    exit 0 ;;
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
  *"/api/v1/admin/runtime"*)
    if [ "$SCENARIO" = anon_admin_exposed ]; then printf '200'; else printf '401'; fi
    exit 0 ;;
  *"/api/v1/admin/wallet"*)
    if [ "$SCENARIO" = anon_wallet_exposed ]; then printf '200'; else printf '401'; fi
    exit 0 ;;
esac
exit 0
''')
            executable(bin_path / 'journalctl', 'exit 0')
            executable(bin_path / 'sha256sum', r'''
if [ "$SCENARIO" = installed_sha_mismatch ] && [ "$1" = "$TEST_ACTIVE_BINARY" ]; then
  echo "$(printf '%064d' 0)  $1"
  exit 0
fi
exec /usr/bin/sha256sum "$@"
''')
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
                'EXPECTED_BINARY_SHA256': hashlib.sha256(new.read_bytes()).hexdigest() if scenario != 'staged_sha_mismatch' else '0' * 64,
                'SMOKE_WEB_ASSET_CHECK': 'yes' if scenario.startswith('public_web_') else 'no',
                'EXPECTED_WEB_JS_SHA256': hashlib.sha256(b'FAKE-PUBLIC-WEB\n').hexdigest() if scenario.startswith('public_web_') else '',
                'REMOTE_DB_PATH': str(db),
                'REMOTE_ENV_FILE': str(env_file),
                'REMOTE_BACKUP_DIR': str(backups),
                'REMOTE_BACKUP_ID': '6488.4-pre',
                'REMOTE_BACKUP_BUNDLE': str(backups / 'verified-backup.tar.gz'),
                'SMOKE_BASE_URL': 'https://test.example.invalid',
                'SMOKE_ADMIN_CHECKS': 'yes' if scenario in ('missing_admin_token', 'authenticated_admin_success') else 'no',
                'SMOKE_ANON_ADMIN_CHECK': 'yes',
                'SMOKE_HISTORICAL_PAYMENT': 'yes' if scenario.startswith('historical_payment_') else 'no',
                'SMOKE_EXPECTED_CLAIM_ID': 'claim_' + 'e' * 32 if scenario.startswith('historical_payment_') else '',
                'SMOKE_EXPECTED_TX_HASH': '0x' + 'a' * 64 if scenario.startswith('historical_payment_') else '',
                'SMOKE_EXPECTED_RECIPIENT': '0x' + 'b' * 40 if scenario.startswith('historical_payment_') else '',
                'SMOKE_EXPECTED_AMOUNT_WEI': '1000000000000000000' if scenario.startswith('historical_payment_') else '',
                'SMOKE_EXPECTED_CHAIN_ID': '1987374788' if scenario.startswith('historical_payment_') else '',
                'REMOTE_STAGED_PAYMENT_GATE': str(stage / 'verify-phase30-public-payment-6513.py'),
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
            # 6515 QA: random temp directory names can legitimately contain '__'.
            # Detect only unreplaced UPPERCASE template markers.
            self.assertIsNone(re.search(r'__[A-Z][A-Z_0-9]*__', remote))
            script = root / 'remote-migration.sh'
            script.write_text('#!/usr/bin/env bash\n' + remote + '\n')
            env = dict(os.environ)
            env.update(SCENARIO=scenario, TEST_STATE_DIR=str(root), TEST_ACTIVE_BINARY=str(old), TEST_SIGNER_HOME=('/nonexistent' if scenario == 'missing_signer_home' else str(root)), PATH=str(bin_path) + ':' + env.get('PATH', ''))
            result = subprocess.run(['bash', str(script)], env=env, text=True, capture_output=True, timeout=30)
            if scenario in ('missing_signer_home', 'staged_sha_mismatch'):
                self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertIn('staged binary SHA256 differs' if scenario == 'staged_sha_mismatch' else 'live signer lock HOME is missing', result.stderr)
                self.assertFalse((backups / 'verified-backup.tar.gz').exists())
                self.assertEqual(old.read_bytes(), old_bytes)
                return
            self.assertTrue((backups / 'verified-backup.tar.gz').exists(), result.stdout + result.stderr)
            check_dir = root / 'backup-check'
            check_dir.mkdir()
            subprocess.run(['tar', 'xzf', str(backups / 'verified-backup.tar.gz'), '-C', str(check_dir)], check=True)
            with closing(sqlite3.connect(check_dir / 'db' / 'scavium-faucet.db')) as saved, closing(sqlite3.connect(db)) as live:
                self.assertEqual(saved.execute('SELECT label FROM evidence').fetchone()[0], 'keep')
                self.assertEqual(live.execute('SELECT label FROM evidence').fetchall(), saved.execute('SELECT label FROM evidence').fetchall())
            if scenario in ('success', 'slow_start', 'success_initially_inactive', 'historical_payment_success', 'authenticated_admin_success', 'public_web_success'):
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

    def test_public_web_js_matches_compiled_source_6518(self):
        self.run_case('public_web_success')

    def test_stale_public_web_js_rolls_back_6518(self):
        self.run_case('public_web_mismatch')

    def test_unavailable_public_web_js_rolls_back_6518(self):
        self.run_case('public_web_unavailable')

    def test_staged_binary_mismatch_refused_before_backup_or_activation_6511(self):
        self.run_case('staged_sha_mismatch')

    def test_anonymous_admin_exposure_rolls_back_6512(self):
        self.run_case('anon_admin_exposed')

    def test_anonymous_wallet_admin_exposure_rolls_back_6515(self):
        self.run_case('anon_wallet_exposed')

    def test_historical_claim_and_history_gate_accepts_6513(self):
        self.run_case('historical_payment_success')

    def test_historical_claim_and_history_gate_failure_rolls_back_6513(self):
        self.run_case('historical_payment_mismatch')

    def test_missing_auth_token_cannot_silently_skip_admin_smoke_6514(self):
        self.run_case('missing_admin_token')

    def test_authenticated_admin_smoke_with_token_6514(self):
        # Fake endpoints need no authorization, but this proves the migration
        # does run the authenticated branches only with an operator token.
        self.run_case('authenticated_admin_success')

    def test_plan_pins_public_web_js_sha_without_remote_writes_6518(self):
        with tempfile.TemporaryDirectory() as name:
            root = Path(name)
            binary = root / 'scavium-faucet'
            asset = root / 'faucet.js'
            executable(binary, 'echo SAMPLE')
            asset.write_text('FAKE-WEB-ASSET-V6518\n')
            expected = hashlib.sha256(asset.read_bytes()).hexdigest()
            env = dict(os.environ, DEPLOY_HOST='example.invalid', DEPLOY_USER='tester',
                       APP_PATH='/opt/scavium-faucet', LOCAL_BINARY=str(binary),
                       LOCAL_WEB_JS=str(asset), CONFIG_CANDIDATES='no')
            result = subprocess.run(['bash', str(SCRIPT), '--plan'], env=env,
                                    text=True, capture_output=True, timeout=10)
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
            self.assertIn('Public web JS gate:   yes', result.stdout)
            self.assertIn('Public web JS SHA:    ' + expected, result.stdout)
            self.assertIn('Plan only. No remote changes were made.', result.stdout)

    def test_incomplete_historical_expectations_denied_before_remote_writes_6513(self):
        with tempfile.TemporaryDirectory() as name:
            root = Path(name)
            binary = root / 'scavium-faucet'
            executable(binary, 'echo SAMPLE')
            env = dict(os.environ, DEPLOY_HOST='example.invalid', DEPLOY_USER='tester',
                       APP_PATH='/opt/scavium-faucet', LOCAL_BINARY=str(binary),
                       CONFIG_CANDIDATES='no', SMOKE_EXPECTED_CLAIM_ID='claim_' + 'a'*32)
            proc = subprocess.run(['bash', str(SCRIPT), '--plan'], env=env,
                                  text=True, capture_output=True, timeout=10)
            self.assertNotEqual(proc.returncode, 0)
            self.assertIn('historical expected hash malformed/incomplete', proc.stderr)
            self.assertNotIn('+ ssh', proc.stdout)

    def test_installed_binary_hash_mismatch_rolls_back_6511(self):
        self.run_case('installed_sha_mismatch')

    def test_plan_pins_exact_local_binary_without_remote_writes_6511(self):
        with tempfile.TemporaryDirectory() as name:
            root = Path(name)
            binary = root / 'scavium-faucet'
            executable(binary, 'echo SAMPLE')
            expected = hashlib.sha256(binary.read_bytes()).hexdigest()
            env = dict(os.environ, DEPLOY_HOST='example.invalid', DEPLOY_USER='tester',
                       APP_PATH='/opt/scavium-faucet', LOCAL_BINARY=str(binary),
                       CONFIG_CANDIDATES='no')
            proc = subprocess.run(['bash', str(SCRIPT), '--plan'], env=env,
                                  text=True, capture_output=True, timeout=10)
            self.assertEqual(proc.returncode, 0, proc.stdout + proc.stderr)
            self.assertIn('Expected binary SHA:  ' + expected, proc.stdout)
            self.assertIn('Anonymous admin gate: yes', proc.stdout)
            self.assertIn('Plan only. No remote changes were made.', proc.stdout)

    def test_historical_gate_plan_stages_verifier_without_remote_writes_6513(self):
        with tempfile.TemporaryDirectory() as name:
            root = Path(name)
            binary = root / 'scavium-faucet'
            executable(binary, 'echo SAMPLE')
            env = dict(os.environ, DEPLOY_HOST='example.invalid', DEPLOY_USER='tester',
                       APP_PATH='/opt/scavium-faucet', LOCAL_BINARY=str(binary),
                       CONFIG_CANDIDATES='no',
                       SMOKE_EXPECTED_CLAIM_ID='claim_' + 'e'*32,
                       SMOKE_EXPECTED_TX_HASH='0x' + 'a'*64,
                       SMOKE_EXPECTED_RECIPIENT='0x' + 'b'*40,
                       SMOKE_EXPECTED_AMOUNT_WEI='1000000000000000000',
                       SMOKE_EXPECTED_CHAIN_ID='1987374788',
                       LOCAL_PUBLIC_PAYMENT_GATE=str(Path(__file__).parent / 'impl26' / 'verify-phase30-public-payment-6513.py'))
            proc = subprocess.run(['bash', str(SCRIPT), '--plan'], env=env,
                                  text=True, capture_output=True, timeout=10)
            self.assertEqual(proc.returncode, 0, proc.stdout + proc.stderr)
            self.assertIn('Historical payment gate: yes', proc.stdout)
            self.assertIn('verify-phase30-public-payment-6513.py', proc.stdout)
            self.assertIn('Plan only. No remote changes were made.', proc.stdout)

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
