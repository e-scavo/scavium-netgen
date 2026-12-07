"""6552: guard Testnet/Mainnet acceptance criteria and deferred prerequisites."""
import json
from pathlib import Path
import unittest
from copy import deepcopy

POLICY = Path(__file__).resolve().parents[2] / 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_TESTNET_MAINNET_Corte6552.json'


def verify(data):
    if data.get('format') != 'SCAVIUM_IMPL26_ACCEPTANCE_POLICY_6552_V1':
        raise ValueError('unsupported policy')
    m = data['milestones']
    required = ('PX1', 'PX5.1', 'PX5.2', 'PX5.3', 'PX5.4', 'PX5.5', 'PX6.1')
    if not all(name in m for name in required) or any(m[name].get('general_milestone_closed') is not False for name in required):
        raise ValueError('general closure not evidenced')
    if m['PX1']['testnet_legacy_migration'] != 'NOT_APPLICABLE_FIRST_INSTALLATION_IF_NO_GENUINE_LEGACY_SOURCE':
        raise ValueError('legacy scope misstated')
    if m['PX1']['testnet_current_backup_integrity'] != 'REQUIRED_NOT_YET_ACCEPTED':
        raise ValueError('SQLite current backup gate lost')
    if m['PX1']['mainnet_backup_restore_readiness'] != 'REQUIRED_BEFORE_MAINNET':
        raise ValueError('mainnet backup gate lost')
    if m['PX5.4']['testnet_local_systemd_recovery'] != 'ACCEPTED':
        raise ValueError('local systemd evidence lost')
    if m['PX5.4']['testnet_distributed_failover'] != 'DEFERRED_NOT_REQUIRED_FOR_TESTNET_FUNCTIONAL_GATE':
        raise ValueError('testnet distributed failover scope changed')
    if m['PX5.4']['mainnet_distributed_failover'] != 'REQUIRED_BEFORE_MAINNET':
        raise ValueError('mainnet distributed failover gate lost')
    if m['PX6.1']['real_qbft_ecdsa_proof'] != 'PENDING_AUTHORIZED_REAL_READ_ONLY_CHECK':
        raise ValueError('QBFT proof prematurely accepted')
    if data['flutter']['start_parallel_to_faucet_closure'] is not True or data['flutter']['source_repo_available_in_this_zip'] is not False:
        raise ValueError('Flutter source/parallel status misstated')
    if (data['historical_global_percent_complete'], data['historical_global_percent_remaining']) != (82, 18):
        raise ValueError('historical percent modified without audit')
    if not data.get('no_automatic_general_milestone_closure'):
        raise ValueError('automatic milestone closure prohibited')
    return True


class PolicyTests(unittest.TestCase):
    def setUp(self):
        self.policy = json.loads(POLICY.read_text())

    def test_operator_agreed_policy(self):
        self.assertTrue(verify(self.policy))

    def test_fail_mainnet_ha_relaxed(self):
        p = deepcopy(self.policy)
        p['milestones']['PX5.4']['mainnet_distributed_failover'] = 'OPTIONAL'
        with self.assertRaises(ValueError): verify(p)

    def test_fail_legacy_marked_done(self):
        p = deepcopy(self.policy)
        p['milestones']['PX1']['testnet_current_backup_integrity'] = 'ACCEPTED'
        with self.assertRaises(ValueError): verify(p)

    def test_fail_unproved_qbft_closure(self):
        p = deepcopy(self.policy)
        p['milestones']['PX6.1']['general_milestone_closed'] = True
        with self.assertRaises(ValueError): verify(p)

    def test_fail_without_flutter_parallel(self):
        p = deepcopy(self.policy)
        p['flutter']['start_parallel_to_faucet_closure'] = False
        with self.assertRaises(ValueError): verify(p)

    def test_fail_reweighted_without_audit(self):
        p = deepcopy(self.policy)
        p['historical_global_percent_complete'] = 85
        with self.assertRaises(ValueError): verify(p)


if __name__ == '__main__':
    unittest.main()
