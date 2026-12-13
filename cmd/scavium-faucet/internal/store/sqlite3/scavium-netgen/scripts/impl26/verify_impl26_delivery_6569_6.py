#!/usr/bin/env python3
"""Impl26 6569.6: durable fixture reuse and complete-suite validation, immutable history and independent copies.

Offline and read-only. Replaying the complete 6569.5 verification chain is
mandatory; no command-line or function option skips historical verification.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6569_5 as previous

CUT = "6569.6"
AUDIT = previous.AUDIT
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.6.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.6.json"
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6569.6/"
OLD_MANIFEST = previous.MANIFEST
OLD_MANIFEST_SHA = "56af82c73225a9fe5cdd706aa9c6771b1a682f47ce1f2b7f01272b6b800cd39e"
OLD_AUDIT_BYTES = 2797486
OLD_AUDIT_SHA = "d080d7d92ad48c067861180378caa4ebbbd882cc10111910a6f8f677644837ca"

# Finalized from the immutable operator 6569.5 base before the delivery seal.
# Runtime verification never discovers or accepts new inventory/hashes.
INVENTORY_SEALED = True
EXPECTED_ORIGINAL_SHA = {'Makefile': '2d7bd98ed68635823ca5c7116adbba8ffac1c70444dbac4f8793d625b82fd30a',
 'cmd/scavium-faucet/.agent/commands.md': 'd825f4a3b18e3e9e91b50256e534a44c4f27780978b65d384ef19cb55733801e',
 'cmd/scavium-faucet/.agent/rules.md': 'fa450bd2e95cbcdb8989cc14e92d174cdd0ddd1b5feaa8e0055813dc1bf43bed',
 'cmd/scavium-faucet/internal/admin/admin_test.go': 'bb41c59604675e409d4a0b15e7a5ad1751759841362312d024daa8217fafaa83',
 'cmd/scavium-faucet/internal/admin/audit_persisted_parity_iter2371_test.go': '82aeac118ff574b3a578e91986b5885c85091ed2c589fc390ccd0076075ed19d',
 'cmd/scavium-faucet/internal/admin/audit_read_iter4674_test.go': 'b420ced2787a549d73d6f974407ab68fc723ef1f90292e32aef5b33e6577b636',
 'cmd/scavium-faucet/internal/admin/blocklist_atomic_capability_iter4015_test.go': 'e295bc8092a8e4eb728d7f0d8f3803b16e7d7459050d6673c11a67b2dfd3db05',
 'cmd/scavium-faucet/internal/admin/campaign_atomic_iter4662_test.go': '00f00d1bf56d7529f44651c126f4fae4236bfcdc0aa051dec2ec13738f3d90eb',
 'cmd/scavium-faucet/internal/admin/campaign_fallback_iter4659_test.go': '7565e2b587f88d1b7e14e4e48ebc2eee212517e824b4756adc4c578984ab1724',
 'cmd/scavium-faucet/internal/admin/campaign_policy_atomic_iter4021_test.go': '83bd6213f707c8e69d161fe543cd7f6ffb47f7370e900a4f94b9d17d9e4c783f',
 'cmd/scavium-faucet/internal/admin/catalog_backend_parity_iter2353_test.go': 'b2ad432d11aa8fb8af0a96dd381f360948911d4350ff89770bfe99e60955178a',
 'cmd/scavium-faucet/internal/admin/catalog_cancel_preflight_iter4089_test.go': '5e16425b1524af78eb8585ec369bbbae0def724d02438ef84612446db4a06904',
 'cmd/scavium-faucet/internal/admin/claim_atomic_capability_iter4023_test.go': 'c8be78b791f87edbf0a1ccac992eb6b6f2aa6e0099a1cc9d7e11670b95ea29e1',
 'cmd/scavium-faucet/internal/admin/claim_cancel_preflight_iter4080_test.go': '35dd19b13a0e66267818a7a2ebcf2266615459b8081a978317ba6e2b6de0e5b0',
 'cmd/scavium-faucet/internal/admin/context_iter4723_test.go': '4c9ce729e41d0004c7c039af716cba59aa7fbd2c36b175f8716969deb55979a7',
 'cmd/scavium-faucet/internal/admin/dashboard_queue_parity_iter2367_test.go': '586e98ee96d9b9746569bd8a1fee4b23ad01bc16bf257afb52dcae850c4ca3d5',
 'cmd/scavium-faucet/internal/admin/invitation_allowlist_atomic_iter4663_test.go': 'c37b76c4faad069134967141eeeaf17f2ed993fcbafd474d0d8789b45d350f5f',
 'cmd/scavium-faucet/internal/admin/list_context_parity_iter4973_test.go': '50490eefee7d5559562cb64df420d5efde8971b5a85cc2b3101c8da04ebf3c26',
 'cmd/scavium-faucet/internal/admin/mode_conflict_reconcile_iter4281_test.go': '0945c4f21222b11584a015f2784fd28c2604bbabc4741755f2af22d968d1f7ab',
 'cmd/scavium-faucet/internal/admin/mode_read_failure_iter4283_test.go': 'b5934120b40a79dfd934bfad677daf5e06c336eadb71a4f0083063a54c9417b6',
 'cmd/scavium-faucet/internal/admin/owner_authority_iter4677_test.go': '20dfa88cc7e89b83ad19de7aef8e431bd6fd8cc62f88b5d5ed86b0d63696a9cb',
 'cmd/scavium-faucet/internal/admin/persisted_transition_restart_iter2387_test.go': '55704631b88d869c38689ee6063050f8381d2d07de20a66521b01b8549714701',
 'cmd/scavium-faucet/internal/admin/persistent_fallback_guard_iter4078_test.go': '3dde1191a3bebd7cf12c8f294c55b613f8dfbc4dce6e2c542514b464ba28b587',
 'cmd/scavium-faucet/internal/admin/read_parity_iter4668_test.go': '6aba256f7a8245284c6965a8bc75a935793705d8e83c62f5ee7a31504729de1e',
 'cmd/scavium-faucet/internal/admin/registration_atomic_capability_iter4082_test.go': 'c70e2bd2fa5878da5daef89b9795a55d81b3a07317f514e07576a59d0b052d37',
 'cmd/scavium-faucet/internal/admin/registration_concurrency_iter4085_test.go': 'd568b940d1d9610b99e0c56304789d2312ddfd9f3d1d2a87b3d072ace9437c65',
 'cmd/scavium-faucet/internal/admin/registration_owner_parity_iter2359_test.go': 'fd9cdfb375c8641d5abc62448ddb06aa8ed67246388ff89f9a4ae6e311d20a14',
 'cmd/scavium-faucet/internal/admin/retry_cancel_sqlite_parity_iter2383_test.go': '96a636b17041506a9252d04b3fb9085bdcaa3ff3d6062e5f638bf6804e8e5f80',
 'cmd/scavium-faucet/internal/admin/retry_rejected_reason_iter4009_test.go': 'de89c5569d246a5038fb44a1b9f6a7470da750add66ade9c256b06a89912a2d8',
 'cmd/scavium-faucet/internal/admin/set_mode_cas_iter4049_test.go': '9b6505e3722ac2d4d29d3f13bce335dee27473852cb7c8991f957cdfc323ff26',
 'cmd/scavium-faucet/internal/admin/set_mode_cas_reader_iter4068_test.go': '648fd38406f46a11081c95ea2bd116b009be03d794edce11509355af64a99912',
 'cmd/scavium-faucet/internal/admin/set_mode_conflict_iter4057_test.go': '8b3a2bb3cb219e26112d8f8d4d8d742843445d57c7a01ad9aa26d7d8a39e8b01',
 'cmd/scavium-faucet/internal/admin/set_mode_corrupt_iter4040_test.go': 'f7b524411692febaef888da73beeed1afb692f28b3ea64842c4f1ca7fe1bc6f0',
 'cmd/scavium-faucet/internal/admin/set_mode_history_iter4039_test.go': '9c134cb01be23205e6a1f72475aabfe14156afcd0f43b1db5949ec1b39fc8e88',
 'cmd/scavium-faucet/internal/admin/set_mode_legacy_iter4060_test.go': '57e5d0df81038ac7f4e6c04e53e574885e40e4050b96f8b2d4785c011fbfe6c5',
 'cmd/scavium-faucet/internal/admin/set_mode_live_cancel_iter4043_test.go': '2926503945a8d338c6525aec721b5cc9ba7885a894c20ec0c9edeea2c49ee9f7',
 'cmd/scavium-faucet/internal/admin/set_mode_live_sync_iter4042_test.go': '0f262144d3e7d07c7cb4bdb8a4affc0f4f51854e0e3e5e3fa292b91ed4c4c830',
 'cmd/scavium-faucet/internal/admin/set_mode_multiprocess_cas_iter4063_test.go': '06891762f41dc8d5f19d501744c82d35ef43ea0436a977e30b772adafdfc2578',
 'cmd/scavium-faucet/internal/admin/set_mode_multiprocess_iter4062_test.go': '790961a4a53b9f20b35c3f95ec07c77b7ea31dc85edf9958aa97d16b63915e0f',
 'cmd/scavium-faucet/internal/admin/set_mode_postcommit_iter4055_test.go': 'ddcb8e6ff1f141db3ca228c58e0dc9bc608f1d3b11910f568da87d3fdf6533eb',
 'cmd/scavium-faucet/internal/admin/set_mode_restore_iter4033_test.go': 'cfa9f21bae3856eb4e26ba7708303a71543c6a61ed4f742f414d683e3ada180f',
 'cmd/scavium-faucet/internal/admin/set_mode_sqlite_iter4030_test.go': '19a358a50e1b85f3a871b1fcac2215edea2946a8a0235104ec6e899ca14d94fb',
 'cmd/scavium-faucet/internal/admin/set_mode_superseded_iter4053_test.go': '6c6f6c9c3a52a843242d3f43b14f04e5d79ae3388811868c8bbfeee6a9608da1',
 'cmd/scavium-faucet/internal/admin/token_atomic_capability_iter4017_test.go': '3324c9229802581d107e6f2a6f4cc06251d673dd863e8d6636f65d97d706e569',
 'cmd/scavium-faucet/internal/admin/token_atomic_iter4665_test.go': 'f4b2d158e0c7efc267343bd35c9b79bcbaccdd7e82b562dfb7a81b4d13ac8f57',
 'cmd/scavium-faucet/internal/app/broadcast_startup_iter2771_2772_test.go': '2914be46895ca3714340b285f1d73da8fb46653921b2023b814362c8b1002ed6',
 'cmd/scavium-faucet/internal/app/broadcast_startup_iter2775_test.go': '9ca9f395eb00331a5715abe0fb28618983599476f42bc0a92ffb02faff4fbcf5',
 'cmd/scavium-faucet/internal/app/broadcast_startup_iter2776_test.go': 'e62f086b87b744353f2a024eb4a1e743819e6067ddb2fac25c972a31dbbb4544',
 'cmd/scavium-faucet/internal/app/broadcast_startup_iter2777_test.go': 'a8e5df45d7563567ab769ce204c6c3be346ed38ec36694dfeb024bc0fa14ed49',
 'cmd/scavium-faucet/internal/app/broadcast_startup_iter2779_test.go': 'f7f1e70e03e7d8ed995c4ee6ebc485e6c258b52f0b838ac91ecbfb8219e82de4',
 'cmd/scavium-faucet/internal/app/live_disabled_orphan_iter600_test.go': '3f94e27835529667cdcef44e85642df3343774be3728797368f2d34b7c5326c1',
 'cmd/scavium-faucet/internal/app/live_recovery_chain_config_iter555_test.go': '6fa47dcdc1cdeadfe54a58138c1fc86a6cb462eb403b478830dee97fc58c464d',
 'cmd/scavium-faucet/internal/app/live_recovery_config_iter558_test.go': '50634ebc81ab2e7a45e45a580366bc15bf927acf89b72a2e0f3b1ac92ed92093',
 'cmd/scavium-faucet/internal/app/live_recovery_inventory_iter594_test.go': '96ba161b9abc8b9debee71b9528e8734de6418aead11519441aa68d380bb06bf',
 'cmd/scavium-faucet/internal/app/live_recovery_lease_window_6488_11_test.go': '6feb8425f9dabf9bbdb4248018ccb99ee19842732e19e12290af904f487b3667',
 'cmd/scavium-faucet/internal/app/live_recovery_orphan_iter597_test.go': 'bf1e1c1c63b70bad0600408e3ebb7785e92f0058a64893a4fd99aab125c8a0a9',
 'cmd/scavium-faucet/internal/app/live_recovery_typed_nil_iter552_test.go': '0848030b351ee4fcb0ada7efb21ca7e3a6dcbe902cb3d8f5c1d52ef60a1de799',
 'cmd/scavium-faucet/internal/app/live_recovery_wiring_iter474_test.go': 'ec7af46c61257e7e68a1257396f16cffdf172e1c71c8b7210d2cb910e61eb7e6',
 'cmd/scavium-faucet/internal/app/live_restart_acceptance_6488_22_test.go': 'f70608ed20d880648e813015f5877204c90f4839cdc5edc91139782e8b0bdd94',
 'cmd/scavium-faucet/internal/app/live_startup_barrier_cancel_iter3408_test.go': 'c26f73bd7a4dd17761ef1f6f9484252361558b0d10b433c8f7d85332cb807220',
 'cmd/scavium-faucet/internal/app/live_startup_barrier_rpc_error_iter3422_test.go': 'b6efc83009683f96b688981281317a8e3a9d79765e9907eedc07d7cb176759fc',
 'cmd/scavium-faucet/internal/app/live_startup_cancel_iter3406_test.go': 'fe1560e2ae9970f7d35118c383078496d48fc97e50328bde679ac8c958b437ba',
 'cmd/scavium-faucet/internal/app/live_startup_chain_drift_iter3416_test.go': '64abea33bb9f47c8bf3ed5f83872909e68f42fb59ce365c2bb59c696e2d2ecc5',
 'cmd/scavium-faucet/internal/app/live_startup_final_rpc_iter3418_test.go': 'b7bcd953287b6b46577adf7264703df5c1faf9e9d7a199b6785831907e11a87b',
 'cmd/scavium-faucet/internal/app/live_startup_recovery_iter477_test.go': 'd6168ff95ba9b7f684fb484dc17bcd4c8b6dd14d1381f72371da81d9e2d99376',
 'cmd/scavium-faucet/internal/app/live_startup_rpc_cancel_error_iter3420_test.go': '8c0e2f00a2f6c475c22db7b0bfecbbaf2df43de30a031b8c624a36fad2d50958',
 'cmd/scavium-faucet/internal/app/live_worker_detached_acceptance_6460_test.go': '2bfe5a8ff7486cc3942b2cf71ecfeafcdb55bc18bd1a182f552f1d69c246f79b',
 'cmd/scavium-faucet/internal/app/live_worker_operational_6454_test.go': '96788fcb9198797a6c0cc43343287c3cf3339a6171750e426e7fcc98b4c429e3',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter2782_test.go': '931efbb6b279679ee45311cab1b9f1bc816fb31104a5df8d687cd02a5b16996b',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter3395_test.go': '0e00ff75c505eaedd9cec1b33aba59fe8ffad397735aec0f629c4244b4a10d46',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter3397_test.go': 'e3df6ef34b3dd99be82d00db960d3c7cb8d8ab20e4188d2890be3c888ac679b2',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter3398_test.go': 'a938d280a69447a284595ecfa4f9b76c6259666a81ed3facf10b9972042f7db3',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter3399_test.go': 'd04a2ce4243ade33d4625e50a71e505cb9ae747adb63089c2dbd395510cc8d65',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter3401_test.go': 'd8beba233640ecb4edb7e5916f53a191e7c0a98f87ac95807b0b5c617ef60342',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter3403_test.go': 'f2ee229dfabb16e50507339d14c89cc228ac83f4d53ebdf96018eb5f1e1908c2',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter3410_test.go': '001613e95486f64f7b39426252235e893f49b5c1c8346b4582932409e5ea2a5b',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter3411_test.go': '005bb0aa13cd2d403dc2fc79497bc34a9752c4d4fc1f3327ba475b2729ed8c3a',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter3412_test.go': '42f8713a6faacfd1183ee81d1b668ef0c3b3dbb0f7644abca498ae72e509f86f',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter3413_test.go': '4836634f90e59b6f693643c61620e88c3c9ed1928c20b9072982e2b769949df5',
 'cmd/scavium-faucet/internal/app/live_worker_preflight_iter3414_3415_test.go': '3e5d362b95e8993f934cc9946e96a6289a43137055c7d5d7f30f75d1a8d83ce9',
 'cmd/scavium-faucet/internal/app/live_worker_rpc_cancel_error_iter3423_test.go': 'ba664c06b7264b8a6d6d3c0233a22dfa2e6edf6cdaf8f3f5714f4c71c58d21c3',
 'cmd/scavium-faucet/internal/app/mode_sync_iter4045_test.go': 'ab04dd88af759ee65dab476128c78d2520aa2f9393ab43cb501cdc862c424e54',
 'cmd/scavium-faucet/internal/app/process_restart_sigkill_6488_23_test.go': '7934ee8d3f85ab6ae7b0ec20e233ac507b12efb1fbb45bee6de5a17e260bddf0',
 'cmd/scavium-faucet/internal/faucet/claim_key_parity_iter5541_test.go': 'e682b2d798146206c49193a3ce1788f1abfb10b4658425480dd6ebf1bfa0419b',
 'cmd/scavium-faucet/internal/faucet/claim_zero_address_iter5536_test.go': 'b148c7fe27ef6c53da1cb69974eff7d63f19aae7c068ae703adaadf1cf6b018c',
 'cmd/scavium-faucet/internal/faucet/persistent_context_iter1524_1527_test.go': '3a9c89341541addb2be1fe31295c0405eabf882abd94ad7fffbd8c6afc348104',
 'cmd/scavium-faucet/internal/faucet/persistent_service_test.go': '710ca9ed08e892e7cae60a05a21410939a03fae6b43bffd86f0e3903302c0f27',
 'cmd/scavium-faucet/internal/httpapi/admin_mode_receipt_iter4273_test.go': 'd3d9429e722fe1263599ce310fd8d86239ee083999da973614b95da1705dcd44',
 'cmd/scavium-faucet/internal/httpapi/admin_mode_reconcile_iter4286_test.go': '95c72a7afa54f536cd811d4ae342be2da9f983d3cda687bc03596fb7687c84d9',
 'cmd/scavium-faucet/internal/httpapi/allowlist_http_iter4235_test.go': '518432eaf47d41317e12bb1a2d45d1885e2147450819b07ef9fe123b7a131216',
 'cmd/scavium-faucet/internal/httpapi/allowlist_key_guard_iter4232_test.go': '39037e7f363f7c30baf35c68759122919b1e2f9df8dbdca65f8bc0219ea61940',
 'cmd/scavium-faucet/internal/httpapi/authority_activation_integration_test.go': '669e37de5031a8305e8b14e01107b50130fbb5c426434504c4c49925cc3b094f',
 'cmd/scavium-faucet/internal/httpapi/blocklist_key_http_iter4227_test.go': '5ca26532a5918cc4919c33ef1ba63c9cadaeaf42745453fb69170dd8c2c3939e',
 'cmd/scavium-faucet/internal/httpapi/blocklist_router_auth_iter4230_test.go': 'bc4bd731fe6c000eb105eefec0d566d92d513d089ecd92ad0f741a5347f768db',
 'cmd/scavium-faucet/internal/httpapi/campaign_atomic_failure_iter4905_test.go': '407958b9f70f52d336b53c63e71bd31e9c53963ac02a47202d8d6c63d605f504',
 'cmd/scavium-faucet/internal/httpapi/campaign_disable_replay_stale_iter4433_test.go': 'de0efc9cac042b7c3995c8b77bfc6472eb89b76c40183fd42a4bf67a24521b63',
 'cmd/scavium-faucet/internal/httpapi/campaign_disable_status_iter4424_test.go': 'dd838e39d43d3f12c608548d58521c04692c8fae0e3291f5dfbd6f9f3d097335',
 'cmd/scavium-faucet/internal/httpapi/campaign_funding_iter6562_test.go': 'db2af260db0f6c405d14247c79909ee2036bbd4395ed01be51cc817fc2625568',
 'cmd/scavium-faucet/internal/httpapi/campaign_funding_owner_isolation_iter6563_test.go': '628ef2d52421f49ebea88e7909761f79d1ba24cd37250ea44e7302f58f8845f0',
 'cmd/scavium-faucet/internal/httpapi/campaign_guidance_iter6564_test.go': 'f266ac83ffdaa0d230ed64a92c9eb7291816f3c23f108403250fd89c3e18f492',
 'cmd/scavium-faucet/internal/httpapi/campaign_keyed_lifecycle_iter4885_test.go': 'b73853121672016889eeb0519702833d3aaef9a4c801fc8b86f6276aaca01308',
 'cmd/scavium-faucet/internal/httpapi/campaign_lifecycle_contract_iter4881_test.go': '7da1162db408211c499d0fafbe09cd39eb1cd92514efc4802df953f8d02dfe03',
 'cmd/scavium-faucet/internal/httpapi/campaign_lifecycle_verified_iter4435_test.go': 'f0902aa109edf0258c284fde3f38e3d44c80ffcb551f50fe4e3a0670c9650a1c',
 'cmd/scavium-faucet/internal/httpapi/campaign_lost_response_iter4902_test.go': '3a7b2731698569c63cb6b588a01976e3a09ac6bfc72a05c06196aae241e90572',
 'cmd/scavium-faucet/internal/httpapi/campaign_multihandle_iter4889_test.go': '0a454e149557f6d3617ed3ad9061988b194768e90d538afb9475119951d10841',
 'cmd/scavium-faucet/internal/httpapi/campaign_mutation_e2e_iter4405_test.go': '12018f4be0e84462dc6dcd691e0473c06e661486d77414b0827fe7446fbca2d4',
 'cmd/scavium-faucet/internal/httpapi/campaign_process_disable_iter4895_test.go': 'f99341a04e1a94d80b707da92f6824596025fc268a9d82acafaa8e06ff0a77c8',
 'cmd/scavium-faucet/internal/httpapi/campaign_process_iter4892_test.go': '2e3bbe374e99c3efaedadf2c72735e01ddaf1a046b789e1c66b612ce60faa341',
 'cmd/scavium-faucet/internal/httpapi/campaign_token_revocation_iter4443_test.go': 'e152752bb88fa9902b5953b202383150a8f342b31f26755fc92515c455da0c1b',
 'cmd/scavium-faucet/internal/httpapi/campaign_update_superseded_iter4428_test.go': 'a6931241b07d4aa841a539b47b5d869983da2de3eef3387af5c11052ddce4d59',
 'cmd/scavium-faucet/internal/httpapi/campaign_verified_process_iter4898_test.go': '94f4a1cce6c7455ad72c4010da84e19234c8e11f8fdb4e1d546368ab4840ec62',
 'cmd/scavium-faucet/internal/httpapi/claim_admin_race_iter3724_test.go': 'c37dd4b7466c57cb493554c9b38a914e1ab61f990337013cc9b27c0f464d3f4f',
 'cmd/scavium-faucet/internal/httpapi/claim_admission_iter6567_test.go': '11ada18269aa21c8e600cdcec8d2af0a395852791c7ca0180e0536b82cb9ba46',
 'cmd/scavium-faucet/internal/httpapi/claim_campaign_integration_iter3717_test.go': '653de055df40554dbb9a427303e2acc3e937c2e643f8ee37c2567491fd3173ff',
 'cmd/scavium-faucet/internal/httpapi/claim_captcha_proxy_integration_6431_test.go': 'a5e63a5ecf6e52578e401d6613c3725525c2f7013aedbbe6d2f1a03fcc928fd3',
 'cmd/scavium-faucet/internal/httpapi/claim_control_key_http_iter4248_test.go': 'c42854c68c9c5f6711aedf09e8dcc715bedf41ef39a752b6cef8e9a2bb93a30d',
 'cmd/scavium-faucet/internal/httpapi/claim_key_wallet_sqlite_iter5542_test.go': 'a4c9ad9a2c787b1176e7a24ba72f412241552e792e6da1ab252eb6d69b91f7cc',
 'cmd/scavium-faucet/internal/httpapi/claim_lost_response_sqlite_iter5552_test.go': '99a1d41e629be7bde65cf835626c2b58268ccdb48bbde80895db88568ad4aed7',
 'cmd/scavium-faucet/internal/httpapi/claim_sqlite_integration_iter3714_test.go': '4f0f0eed00dcf6f62d4db7e3994d5dfaa6c60939bd248939db1b80e4b9554f8b',
 'cmd/scavium-faucet/internal/httpapi/claim_wallet_integration_iter3720_test.go': 'a90c4b0bd5847e31ba4552a29389226d6b1cd0d4a638c71e8f54241f7bf91324',
 'cmd/scavium-faucet/internal/httpapi/claim_writer_reason_iter5602_test.go': 'e272e58135536453e98119a08b7d73306e0df8c46eb6a3fe4c1c89e1371f40de',
 'cmd/scavium-faucet/internal/httpapi/funding_canonical_iter6565_test.go': 'edf808de64973504d78bef5c0229185b211c3f875a3557f86f56bd5a429134f3',
 'cmd/scavium-faucet/internal/httpapi/funding_reconciliation_iter6566_test.go': '6d3256ecb1e92edbc2f238686b3fd0e4812f71c3868eed5fa5e127f91363f08f',
 'cmd/scavium-faucet/internal/httpapi/invitation_create_key_http_iter4215_test.go': '8eaea02381fa496ecac02778dbc7509d2ac3ebac706e0b6241a8384ef37deea8',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_atomic_iter5801_test.go': 'a5e343e21563ad61c73c6e5821995fa12cfdb4c805eacaef05d403b3bf1f7530',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_audit_rollback_iter3947_test.go': '794dafd3bd221466cb5d25102842e74afbf36911d73891482630468bc9848a3b',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_business_preflight_iter5791_test.go': '36ccce9013b5d17f333b56e6d86e9a8faa0d8a7477c06f52bd636a9495e3183a',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_cas_business_iter5794_test.go': 'ada44bb78fc2aec9df7a7219d31120fceb2ab1bc040f646ac5e2e43022bd67da',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_cas_sqlite_iter5517_test.go': 'dd3c19d021e07d3151510a5f80c66d645c5b41193801c5cbb12909338f3fb7f8',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_concurrent_iter3950_test.go': 'd7e380496b07b081b0b288b03010c0af01ccc59f6530b692542f5ef35f6fa902',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_cross_owner_iter3960_test.go': '3d955519f78aee73364be51f27e5e1f6178a0cfc7628716b289b87bb4e6da63d',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_crypto_lifecycle_iter3944_test.go': '6e228a646c3b72ee539e2ca56ea014cbc62e5dc8d5f2acadfbe87e15f72a42bb',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_crypto_sqlite_iter3941_test.go': '75d0a8035808ef942f56408e158820ecbe097cf08b3410be2ca7acb55bd21730',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_diagnostic_iter6561_test.go': 'fb275fe5216054c589d9900e2555b3e63a538f6503d6e04bbfcce8ab659d7f84',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_disabled_token_iter3970_test.go': 'e7e96c70e4903031afd8181510803ee5bc76ac77a15d875f3800d60d2972c964',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_key_signed_iter4164_test.go': '61ca01a25e0b84f520695647218c1f5de1a259d9d84de16cbda9021473293c20',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_key_signed_iter5514_test.go': 'c42ca8b74e7f1196d1d5e5660b228612b8fbb71c6ac91bc1d48691abec54777a',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_lost_response_iter5824_test.go': 'f3b272fa5899827d8f0768bac73312fafd1a621a786de3340ff5f7e812157386',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_return_iter3969_test.go': '10bc40bdc25dd889d7ea29ab0cde51ffbbf50ceae52fb1a00cd59a1367432537',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_signature_canonical_iter5887_test.go': '468d7c4671650ab11ef4d1c2388b9a338303c17199b8db309e9c8f40c58d1002',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_signed_business_iter5793_test.go': '468b6e66793d7746aad7c69ebfb96d458838afda907d56492f2cb3c900d2b673',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_signed_list_iter3956_test.go': 'd9b2859bf86a0f9b1ec7e58eb648a20ed55e2c93339b0d4270f18165f1d38837',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_signed_preflight_iter5785_test.go': '48c0f3618e55f95f6220d7fc9c1c76386bc4b8fa7edcf59b64a8abc276540885',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_sqlite_iter3938_test.go': '5c0bd19bcfdfeb90150b96ca6381f862aeac9b0e9767f850621a854a13b01dc8',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_sqlite_recovery_iter5504_test.go': '4be509d36adadbae19b69dfa4f0d71931f222f5b1682b8a13dd03be8520b2f8c',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_token_ownership_iter3963_test.go': 'ec4cb92c16bf21c911a55aa86e43bdd43a81e3e3eb526c521b175bbf5f051984',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_transfer_iter3966_test.go': 'db24ad5f6383ed8fea1e7e235b1be80b8d98561762704e56b0d1b01b88e73948',
 'cmd/scavium-faucet/internal/httpapi/owner_campaign_wrapped_store_iter5832_test.go': '527798a579bb2c7106aff797da33445a4107434103d7463d9b84ee6ee4654dd6',
 'cmd/scavium-faucet/internal/httpapi/owner_catalog_iter6569_test.go': 'd4ad540cf382683b89f1edf56cf88b3f153efeffd0360e83e1979fb55f1c8da1',
 'cmd/scavium-faucet/internal/httpapi/policy_key_iter4261_test.go': '71a0f224e44d0a1e5e3ec3dcd93742d608034844b0c4c8a7d2f7d88f2b213b06',
 'cmd/scavium-faucet/internal/httpapi/public_claim_history_6488_27_test.go': 'f43359317a180c43b1482b3e0ffccb5c1db52ca23c3164501b444c4c5a56e9f7',
 'cmd/scavium-faucet/internal/httpapi/public_claim_payment_6488_24_test.go': '16d71118718c1f00a248e0823b5c43bdc0cf091d709756016cae6cf885b6c592',
 'cmd/scavium-faucet/internal/httpapi/public_claim_retry_6395_test.go': 'ebd6f5217b2ebd71e906c2d848f369914ac401d72f9b368ef6712b7e62eae8c3',
 'cmd/scavium-faucet/internal/httpapi/public_proxy_e2e_6443_test.go': '2bbd549c929017d783ffd1d72c9fde6b88fc5a9d053abca0c615c47030c3e57f',
 'cmd/scavium-faucet/internal/httpapi/token_create_key_guard_iter4294_test.go': 'bf4d417376d31c29764b80c16f8b0a9de54cd4e92e685a39cc9f3c1872da1bc1',
 'cmd/scavium-faucet/internal/httpapi/token_create_key_http_iter4211_test.go': 'ac4cc359a7c9684dbd3bd36e5c187c0b8736bfe3523b5c0abc9e55e5d89d6daf',
 'cmd/scavium-faucet/internal/httpapi/token_disable_key_http_iter4190_test.go': 'da461307c4df0a5df797822c1645024b2d9d31feace539a81270ae2a9d28c1bb',
 'cmd/scavium-faucet/internal/httpapi/token_disable_missing_iter4455_test.go': '4c8303bbc20eaa8cda52c5caccc001ea5972f83606983459c0d178d23d562f4d',
 'cmd/scavium-faucet/internal/httpapi/token_mutation_cycle_iter4447_test.go': 'f7ad48ae4dab97963031f0c4dfa30498d9449afad48075f78b2e7a8ee50959ed',
 'cmd/scavium-faucet/internal/httpapi/token_update_contract_iter4851_test.go': '837b35620e51d46c9eb4c04706ab46fa24f5b868aa1a631ecf62d53ec6ead785',
 'cmd/scavium-faucet/internal/httpapi/token_update_key_http_iter4199_test.go': '59e14f6683a9235362dc5e27890e4b5f8ab559312ef0cdfbe72ada806b2bb95f',
 'cmd/scavium-faucet/internal/httpapi/token_update_reactivation_iter4451_test.go': '30689a86b884ca4a3e8a8186370c37eaf190682b783ff3844e5f7903397f5085',
 'cmd/scavium-faucet/internal/httpapi/token_verified_revocation_iter4442_test.go': '9ed0f9f15459c8d87662f8c49b7630370eebb242a3b44cb5200656a351d0dab7',
 'cmd/scavium-faucet/internal/httpapi/verified_activation_auth_iter4390_test.go': '51efed7365fe3703a448cf8842c0e0425503a6be957e2924c4a1cc6ed740031a',
 'cmd/scavium-faucet/internal/httpapi/verified_activation_campaign_cancel_iter4378_test.go': '2103d3e5b2131d4cc269fc4f7b2c80136f75ac8a1e0495c114450000fddd484e',
 'cmd/scavium-faucet/internal/httpapi/verified_activation_e2e_iter4369_test.go': '48cc0bec0a53fdc185772fa8077ca116b9444537156d2f4c682e70af4e1e8ef7',
 'cmd/scavium-faucet/internal/httpapi/verified_activation_key_scope_iter4387_test.go': 'a992aae51673a1e7a889372118732f4805ecc870e94aacdded578ab3a3a2a2dd',
 'cmd/scavium-faucet/internal/httpapi/verified_activation_parallel_iter4381_test.go': '5e70fde8e4b0fe83fcdc07d9fca0ce20f75e59a3dab905861b6baefab239f882',
 'cmd/scavium-faucet/internal/httpapi/verified_activation_policy_race_iter4375_test.go': '24475b7707d9111edff0975eaba01355dd4a715982d3bb017f9990c11ca8b171',
 'cmd/scavium-faucet/internal/httpapi/verified_activation_restart_iter4384_test.go': '9a9f2c377cd8ca327a1480c0c383aaed9da5e8e9dba6f2886c5128290a8f6c80',
 'cmd/scavium-faucet/internal/httpapi/verified_revocation_asset_binding_iter5402_test.go': '6070bae5ba4639110e63f710d6970a347d3c129e4ee66736d82d4b3f587712a2',
 'cmd/scavium-faucet/internal/httpapi/verified_revocation_cas_iter5484_test.go': '6dd4da5bcf55f85938f3f21a1109f4d7bd27f4a36af49dd001b5a08f385c5570',
 'cmd/scavium-faucet/internal/httpapi/verified_revocation_commit_cancel_iter5549_test.go': '4f976b9e869d5677be8cd026f4e1c06ad70b8910d02f1a3556540509a512ebad',
 'cmd/scavium-faucet/internal/httpapi/verified_revocation_iter5353_test.go': '16204d2ea61469a9f0e013fa4452353e79c38f4d3bf16c7b173290cc60363ac1',
 'cmd/scavium-faucet/internal/httpapi/verified_revocation_rotation_iter5395_test.go': 'bd6ad7bffe39fd779755b434afab6309833deb22b3967517f975a06b8165ef19',
 'cmd/scavium-faucet/internal/httpapi/verified_revocation_storage_iter5478_test.go': 'ea407f1dfe1cd07eb825fb742277bf507ac8a0b42522654808790848531c6df4',
 'cmd/scavium-faucet/internal/httpapi/wallet_approval_cooldown_iter5637_test.go': '27b94de5de4355247b69c4329a42e2dff55bf1c415178cae79a31400a1cc9d77',
 'cmd/scavium-faucet/internal/httpapi/wallet_challenge_recovery_iter5493_test.go': '74ebc682f34600ad34d05e4ff7adfb3b0bf19a3b6f24f07ac5bf74d51b164c2f',
 'cmd/scavium-faucet/internal/httpapi/wallet_default_summary_iter5598_test.go': '3fdf36533b9c0116a0b589d63b1b450ac8e139ba45feac0c12384694cde1dab7',
 'cmd/scavium-faucet/internal/httpapi/wallet_durable_rate_iter5715_test.go': '7f60dc8f095b6d3b05ac41f8eb0ccf76ba6bd2ca40e3219fe782dbfc0a0deb41',
 'cmd/scavium-faucet/internal/httpapi/wallet_eligibility_budget_mode_iter5586_test.go': 'e9bfc9cadf2b5018ce522f7d72fd841e3782e5517f1f0c99a4bc0b31684f3c86',
 'cmd/scavium-faucet/internal/httpapi/wallet_invalid_token_iter5701_test.go': 'f23d67e6a2b619170fa4ecb9db957d308af6f7f0496c3ab9bd8a5a4b3fa565a7',
 'cmd/scavium-faucet/internal/httpapi/wallet_legacy_case_iter5697_test.go': '376322a1b6661dc4becc2f9df91c3fe27a9ee8e4027063f5667854046faaaae6',
 'cmd/scavium-faucet/internal/httpapi/wallet_pending_conflict_iter5495_test.go': 'a9f345f07c345d704f3fe2c6536fe5be1cc8988d6bc494a4892f32e3833ab573',
 'cmd/scavium-faucet/internal/httpapi/wallet_registration_sqlite_iter5488_test.go': '7cbf9db405bede648c970ee63a2fa1b65bd40950d53cfaabd45e307213c06cd9',
 'cmd/scavium-faucet/internal/httpapi/wallet_web_sqlite_6372_test.go': 'c3099868c4f728605586430ebfc4c10045fa9a0d39d487ce28cbd0535109d767',
 'cmd/scavium-faucet/internal/httpapi/wallet_zero_sqlite_iter5535_test.go': '43f0bb9392b08e35c1fb1379fe8a8faf572a248fc2fa1210456bddc1804715e9',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_ip_canonical_iter6159_test.go': 'ffcb7dba44d526c5892d3ed9f2a727be354cdf76be43d69190627a2c3542b4ee',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_ip_legacy_iter6161_test.go': '9e6b7db06262b6973656c53b4123f365fbdda097c3a70a8101bf9cd13764244a',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_legacy_backfill_iter6164_test.go': 'bc317fc275ce49a21312085fd3fc120c5850bc307e6ceb45a40e6de348e2f22a',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_legacy_backfill_iter6216_test.go': '911d2bbcd86fd506a8574aba6ef36aa0501d141696408d4c9314b1a5b8282139',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_legacy_backfill_iter6230_test.go': '2a0bc48e140a861235074f3d3bedba45f7dcc509eb1a62f64094d03de236913c',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_legacy_preview_iter6189_test.go': 'ddc14dafe0166ea2bad42812b67f51de52cda2b463c00ac9b472535f728a9c5b',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_legacy_preview_iter6195_test.go': '5fbfbc69cb6de839da65cc1f37ca9aabaf22fc8bb6ee51429e459abf4431a3b0',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_legacy_preview_iter6207_test.go': 'f0e54e7185b09812d6075cb0dc1483b6f34cb071f42c8700300fe6efe00f1eb8',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_autoincrement_iter6219_test.go': '6b46281955ada6e1bd1266cdf04ecb1d817f0737a3cd3dcbd294cbe5d4c5a9c5',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_cursor_bounds_iter6314_test.go': '22a8bce270b9933aad295b69eb86c9ada84a9faa8d6a944c53cc0fc908d7aa5e',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_ddl_iter6221_test.go': 'd71bdf293c9892341896e8720f948deba175d2261e184bc377c92d7508546f1c',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_direct_page_iter6312_test.go': '2a8a396eb7c65d80cee9588ba87a82cfa27154b2089d7967813f4f00425f0da3',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_future_marker_iter6276_test.go': '08df05bedce56c0eea55f9f60440bb9fa7ef2e3f3c31ac53701c2c8e20b3889f',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_index_iter6201_test.go': '53d490a1d3261e5d42bc8726fc57d4dd966c6c629c2007fb99e03af6c3cd13a9',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_index_iter6218_test.go': '48a2080e23f49384d0c7562ec5d263ce1448f094df000993172b13cda1239be5',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_indexes_iter6204_test.go': 'dd31bd7a6a9fa7f79404f43df3f2cbac024aa433382d7c79272f2accdced90bf',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_marker_chronology_iter6289_test.go': 'e663cfeb284b00376c3eeaad8db7e2bee27f6c3b9c67a76f59bc1cd6e073f43f',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_nil_inputs_iter6254_test.go': 'a5a1b6c57ff743a889305e6af6a930d252985adb3fe97044a32e1dc44b8bb983',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_page_sequence_iter6319_test.go': 'be22debb6feee1029ec53a75296bb3f1886da46cb9117a60b425729f550dd0de',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_recheck_iter6325_test.go': 'e3b94a8ab98ea05599b0428f8ceb8905479f1a9483ffb2417847be31861e86e9',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_row_ids_iter6307_test.go': 'de4a827adf0d459f7e985e8212bec7d9de7b128d066717a816118947885d07f8',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_row_storage_iter6321_test.go': '33aac82477d2c0c92bbd46a03bf25cc0c5588ecf09c895f9c39278030c5840ee',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_sequence_iter6298_test.go': 'f1bd86a57a030adf5244ea5113c55be4513f77d6537c56e7f563f78541d23b39',
 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_storage_iter6269_test.go': 'ca4dd1313608d9a9fc69f85eebb12b9f5de6b568611713e84c49e56a8db1c529',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_chronology_iter3200_test.go': '3d5d5e72986a02d9daf5d76b179b2b6241165c529b8a197a8066db8759526c50',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_claim_chronology_iter6287_test.go': 'bfec887d3dbbab577fb69a6ba5a0c9f667cd73204da1aa36c1f9a3d2c978ff85',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_claim_storage_iter6310_test.go': '8ed9693acaafa6f507b3ccf95e771f745650e646d249d071be8c12487d01980f',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_foreign_barrier_iter6296_test.go': 'ac4251e0077bbbc696fef703550bb4e12f5e90836871fb390dfed488f91e5a6a',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_global_fence_iter3856_test.go': '92ce6a378ec8a7126535ae6207c0a566c0c8824e96b4102c5a91b1412ba7323f',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_pending_versioned_iter6272_test.go': '504ecfbcb34e17f399f9939272ce05f9cbe98baa4be413d2ae72ebdde1758085',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_rowid_iter6323_test.go': '9d10363048c6b3442633ccf2d480147f644f1f916c0315700431baa9a9243b12',
 'cmd/scavium-faucet/internal/store/sqlite/ack_lost_response_iter2746_test.go': 'e2daa2e588f7c7236b46344947825cd02d9c01346b889a0820914f21f0603712',
 'cmd/scavium-faucet/internal/store/sqlite/ack_maintenance_time_equivalence_iter6294_test.go': '3f9180171dbc0c94ca0bd6b8147cb29264ed0086b2a96a2cc1dbc508a53e4588',
 'cmd/scavium-faucet/internal/store/sqlite/ack_receipt_inspection_iter2752_test.go': '18492254e974c9ee21dc929a3f6bb50e967e3345bceffbf0f7ffc5887afbb177',
 'cmd/scavium-faucet/internal/store/sqlite/ack_receipt_inspection_iter2754_test.go': '99a591971875f2e2dc1cb488c2f2cf9ffd2eb1f7a237a79a326aea637a927426',
 'cmd/scavium-faucet/internal/store/sqlite/ack_receipt_inspection_iter2755_test.go': '95dfc5428bf60c69c6f64fb576fddd679c67b4a92083fbc46741de27488b9cb5',
 'cmd/scavium-faucet/internal/store/sqlite/ack_receipt_inspection_iter2756_test.go': '78d1684f2ab46f1841164c2d1ecfc1589abb129e022adf17bc551aefea18243e',
 'cmd/scavium-faucet/internal/store/sqlite/ack_receipt_inspection_iter2757_test.go': '3b08c20eea91211db324f38050fdae2ab54b48f52dbd3341bb1c92a60113704b',
 'cmd/scavium-faucet/internal/store/sqlite/ack_receipt_inspection_iter2758_test.go': '64a6c9883d6c8c50c41c82676e4faceaa6defdbe5db06588c5046eee38056f33',
 'cmd/scavium-faucet/internal/store/sqlite/ack_receipt_inspection_iter3197_test.go': '838b0da818f228929d047974e515fbc851448a08971e2e3dc4d88cb707b70b51',
 'cmd/scavium-faucet/internal/store/sqlite/ack_recovery_endtoend_iter2764_test.go': '016221bd820343088febff3ac1393688da38bb22a010c5e6dc527935bf165d3d',
 'cmd/scavium-faucet/internal/store/sqlite/ack_reservation_storage_iter6274_test.go': 'c7dda8fdfbf9b8c797bd19c47a8cdae3596c5feb44693469ef35fe869048c876',
 'cmd/scavium-faucet/internal/store/sqlite/ack_restart_lifecycle_iter3206_test.go': '2eae4a3a36946de7e97a0d1d80354d47698913e330e90688d04d730087aabae7',
 'cmd/scavium-faucet/internal/store/sqlite/ack_rpc_restart_iter3853_test.go': 'd833673cd8ea9c3c5876ceda0cf6cf11f6c7b1e8496065d219bf863ef205dafd',
 'cmd/scavium-faucet/internal/store/sqlite/ack_rpc_trigger_iter2744_test.go': 'e2ff697f9893a56aae137d5911943badc03fdc65c9341689699dce020d483fb4',
 'cmd/scavium-faucet/internal/store/sqlite/ack_rpc_window_iter2732_test.go': '7d1b75c63cdb7261d60a88994c6b4b3d5100d4fd48d489a26baa9cbff4e54d38',
 'cmd/scavium-faucet/internal/store/sqlite/admin_audit_reopen_iter5912_test.go': '3d4eef0a649a71685fcd9e655bb6fa2f32993155b8f3b2a8a397ab11dfc17029',
 'cmd/scavium-faucet/internal/store/sqlite/admin_create_reopen_iter5992_test.go': 'cb98addb225902e89100ceb0726190a617354b81c44b238feafd3bf2c60c12d5',
 'cmd/scavium-faucet/internal/store/sqlite/admin_mode_receipt_iter4272_test.go': '059a399b140e86b90b742a5ed2a7402f27ee8139272e9a79349da195c886d25e',
 'cmd/scavium-faucet/internal/store/sqlite/admin_mode_review_key_boundary_iter4474_test.go': '5c2175151ecffa619227d5f254c77293b991425c418cf6a6bfe90b4248d2fe5e',
 'cmd/scavium-faucet/internal/store/sqlite/allowlist_multiprocess_iter6006_test.go': '99cd7c275e258ca9573259eee6c59186f90b97dd82693d310a07ce90a6d49245',
 'cmd/scavium-faucet/internal/store/sqlite/approval_accounting_time_iter3565_test.go': '5488c670468dac2972fd7922075e30774e88f7dbe2d864ab5bb567a3f0ba80ef',
 'cmd/scavium-faucet/internal/store/sqlite/approval_active_campaign_iter3355_test.go': '607368fab2844013b40bba761a3205ebf23122e9c6f1ee9232810ac7b85ee2a4',
 'cmd/scavium-faucet/internal/store/sqlite/approval_allowlist_atomic_iter3364_test.go': 'de912d85bf1a2c2bdb8d9f320f0275774e63c8de8e877d32c2170748a64baccb',
 'cmd/scavium-faucet/internal/store/sqlite/approval_boolean_integrity_iter3342_test.go': 'a49366234eb5071da9741eaf4e57a099324458b7e0cf6e88fe40cfc7b61409b5',
 'cmd/scavium-faucet/internal/store/sqlite/approval_budget_arithmetic_iter3429_test.go': '76b20d5080120dc9e23f110c6f8d69f4c246ee945b655fdc5be1d32643035470',
 'cmd/scavium-faucet/internal/store/sqlite/approval_campaign_identity_iter3343_test.go': '08d3706103e67adf41bf8fbf76b724019feec24887583b13592a045e98363aae',
 'cmd/scavium-faucet/internal/store/sqlite/approval_campaign_provenance_restart_iter3462_test.go': '7dd0a40582f986a878a6beb35c3e2d3f5abde54eac9eb0593fb7900434d9924d',
 'cmd/scavium-faucet/internal/store/sqlite/approval_campaign_scopes_iter3358_test.go': 'e3bd877f1bae185280d3d2b9cad65012fdbc68369e933cea74e0359e0ed4f004',
 'cmd/scavium-faucet/internal/store/sqlite/approval_campaign_window_integrity_iter3351_test.go': 'fcf27a5ce9f27a504ae42088452bbb508e3b69c2ccaca870408a75b7fbe99264',
 'cmd/scavium-faucet/internal/store/sqlite/approval_cross_restart_integrity_iter3594_test.go': 'b9f98177badc3999e05118be8dbd1810defc16f1c5cf89ef7b268b37f64fb154',
 'cmd/scavium-faucet/internal/store/sqlite/approval_cross_writer_boundary_iter3585_test.go': '013bfc254728ba9a248123400cea2da1b4fc72baaa6e47e359a6443a7db2fba7',
 'cmd/scavium-faucet/internal/store/sqlite/approval_cross_writer_iter3575_test.go': 'c8cd325bb4f3fe8edc1a0dba060fd8db80a512a207e66e6de290cd78bb381d56',
 'cmd/scavium-faucet/internal/store/sqlite/approval_enforcement_consistency_iter3353_test.go': 'f4d180760334cb7ea554084fb3dfdaf312515295958ff0d960fc1ffa70c49d7a',
 'cmd/scavium-faucet/internal/store/sqlite/approval_exact_boundary_iter3591_test.go': 'f3bbb9272962d36c068478e7f9e91c79608dd173aca4c18443c64a8e7d102868',
 'cmd/scavium-faucet/internal/store/sqlite/approval_idempotency_window_iter3472_test.go': 'c78f38ac281ce078a2c261dc85d18cd502c8723e7ccdbba43d3c334bc83f49fe',
 'cmd/scavium-faucet/internal/store/sqlite/approval_invite_idempotency_iter3360_test.go': '8a300af3a4e798cb97f039581be89ba1ffb288b3a83c6fb12056209127d631eb',
 'cmd/scavium-faucet/internal/store/sqlite/approval_invite_rollback_iter3363_test.go': 'c9e5115247e5cce45354bca0fe408bb5ee2764ecb702ecc29e400207bce1acf6',
 'cmd/scavium-faucet/internal/store/sqlite/approval_midnight_snapshot_iter3588_test.go': 'cab92c31a42ad162f4bbcdc15c9448f22d9c3be4a0f3f468e5acacf5c99684de',
 'cmd/scavium-faucet/internal/store/sqlite/approval_monetary_integrity_iter3344_test.go': 'a6b626c630cb39847dd610961cf7965361f8c9b32f00c011c2b2ef283d8db363',
 'cmd/scavium-faucet/internal/store/sqlite/approval_negative_budget_writer_iter3469_test.go': '38660a6a1226f5f156f4352c2f7707d2fe867339adeb462df9faa84623169bee',
 'cmd/scavium-faucet/internal/store/sqlite/approval_no_campaign_evidence_iter3460_test.go': '7d598878e7bf7d723e86e430306cb5cdbc9b641947ef670c8a10a345fbcd8c56',
 'cmd/scavium-faucet/internal/store/sqlite/approval_policy_alternative_iter3323_test.go': '2680358abf0dd5f79a4fab6f15c705bc86a8518c398b3b83d3fb2767e86d3cc0',
 'cmd/scavium-faucet/internal/store/sqlite/approval_policy_context_iter3309_test.go': '1e7c114896e39389f6bda2d5867b72e4ba329b5794c7afa62d4496943f304ae3',
 'cmd/scavium-faucet/internal/store/sqlite/approval_policy_eligibility_integrity_iter3426_test.go': '96f271dca996865f0a4665a95bb60bbadaa95c13a18fd0cc95e4ea538ee0a283',
 'cmd/scavium-faucet/internal/store/sqlite/approval_policy_eligibility_iter3304_test.go': 'f3f373787ed20fce9916416c553f1f0bcebc175c574fca06621cc59678003ae0',
 'cmd/scavium-faucet/internal/store/sqlite/approval_policy_enforcement_iter3313_test.go': '6bdc55c2820550093a3f2e189054ab2c0918f8dfb2a17423a65a7fe09dd25924',
 'cmd/scavium-faucet/internal/store/sqlite/approval_policy_snapshot_iter3300_test.go': '730b642188bc397591c9297007035432f526d219e6094ff2f2cb9aa2063fe747',
 'cmd/scavium-faucet/internal/store/sqlite/approval_policy_statuses_iter3320_test.go': '06ca6f438977c56849c388762b7ad3e23a808b5951c0cee6801d29bde23551c8',
 'cmd/scavium-faucet/internal/store/sqlite/approval_policy_usage_iter3318_test.go': 'a80a0cfffcc930721df825f5c262669efab884442b6f400a9db15393fc964c4a',
 'cmd/scavium-faucet/internal/store/sqlite/approval_policy_version_consistency_iter3340_test.go': 'cbbae165df63a906ea967c42ae64a87d68627491a774c540953114708c915ab3',
 'cmd/scavium-faucet/internal/store/sqlite/approval_snapshot_integrity_iter3435_test.go': '7a046b47ce34a9524239963ee383a88315895967a8137547f34fafcd4a071811',
 'cmd/scavium-faucet/internal/store/sqlite/approval_status_writer_iter3466_test.go': 'cecd42820dc16ef431985c96fd7f45ef6c65cd9d9850227df67510cf4d9481a1',
 'cmd/scavium-faucet/internal/store/sqlite/approval_timestamp_integrity_iter3346_test.go': '28c1f9d425efa3e7f0deb89f939eb4c9296693959d57ff450e43fb547a8aab74',
 'cmd/scavium-faucet/internal/store/sqlite/approval_window_integrity_iter3348_test.go': '4c4fc4845bd531b8ec3b62f26c1bb85ccc201fc6d8fdf1a18d065bee8a3fadde',
 'cmd/scavium-faucet/internal/store/sqlite/approval_window_membership_iter3433_test.go': 'cb022d89e8aadf74edb25ce0ec2925b63226c6dbc8ba26d659ee243039632756',
 'cmd/scavium-faucet/internal/store/sqlite/approval_window_required_iter3431_test.go': 'b49bb915931a19c7ecc942b8d448a79d0b5664d14e33b0d2247ad5ec6aff37ef',
 'cmd/scavium-faucet/internal/store/sqlite/approval_window_writer_iter3465_test.go': '69b7ae656f8cc1bc1fa1e61b3ba1fbeddba910e046429bdc738f865212ff8582',
 'cmd/scavium-faucet/internal/store/sqlite/authority_activation_campaign_multiprocess_iter4346_test.go': '2940e2e35e99b071c78d5117a72429d0c6f6d94ebb1be347c4b4494786846494',
 'cmd/scavium-faucet/internal/store/sqlite/authority_activation_multiprocess_iter4343_test.go': '8549b7f54044da8707947b65d8e93818960e72f224d50cbbc19cbf4e4957ca90',
 'cmd/scavium-faucet/internal/store/sqlite/blocklist_multiprocess_iter4229_test.go': '75dbf89e218ff77a5ffa1e433ead7729e636b153d30f659722bb776abe3fd9b4',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_atomic_authorization_iter2723_test.go': 'd2de2153b61bd85ab50e18cbb11f792e8dd4a09a755908e2a97088f5bf97090b',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_begin_journal_iter2923_test.go': '6b20c045a7752bedaf444e1dc5928965a90078a2a59187c8438c3becc7d3aed4',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_begin_trigger_iter2919_test.go': '196bce35d9213e02856662c168c51da9c89cf8a545784beaf87f639fe97d3276',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_chain_evidence_iter2703_test.go': '84f62e6e9dc4072a5d5b187644d5655efebe4123d6350ac82609c059b5e7dc4d',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_chain_identity_iter3859_test.go': 'f30e5f1eabbbf929146887d23306e0ef13755c4677bc6e13a1081cfc7595e7e8',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_chain_switch_iter2742_test.go': '8d2c2e648d9722e7439019971c8be5091fef686800ad4c411c589edda43830b7',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_close_iter2710_test.go': '355634a711e61e38d65a446f724732df7458f7d4e6ad9a84d96b16978b16e384',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_confirmations_iter2760_test.go': '352c1e623d87bbdac8a3a95dafe2093695122901c1199284ea742cdc5ddf40ab',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_end_journal_iter2730_test.go': '9bda08d0e5b611f53b7fae3d651f7873cffac5e89309ec7dd1ed2bb8a6f9f829',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_end_journal_iter2924_test.go': '14948afd42b8e3f3417f03c084e560bed07dd0b3fdfd34427e1ddd1d35f911f9',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_end_trigger_iter2917_test.go': '5bc266cfee0a4e26baa2248efac863651b1c26c520b949e77ebe3b606a2ceadf',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_fence_overlap_iter2926_test.go': 'a824e3cc42a3cda4a37107d04e153777d950410dd29f3482c62116aa1e8e7414',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_fenced_expiry_iter3264_test.go': 'a195590bd54ba9b98715b76b245e8ee8e3455f8733721732ddd26476e97936c1',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_fenced_handoff_iter3253_test.go': '7f6070b86102c4deddb791b0b262386ed5346377dc6cd5679705ea51e4eb0575',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_fenced_renew_cancel_iter3259_test.go': 'db5f499d99ae037773f1bb3d1c247c4befb4d5f6537a424bf328462632bfb840',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_fenced_takeover_iter3256_test.go': 'bc0c028395e2354bcc756957ee9bd392269955b2cfebc40fc6b14c79846821e8',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_finality_head_iter3868_test.go': 'a6ac3003dea15765a461ac04487113e2db8656d07c088ea7293d430c68107ef5',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_finality_recheck_iter3865_test.go': '3288ab82c93d0ac4df541220680faad252526af1c3bb5523f0106f4ddf08bdbb',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_handoff_chain_iter3890_test.go': '3509a326316c0e256cc2530b33a37c3d7a8265ce62c8d280e20544b2d2b7ad21',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_handoff_concurrent_iter3898_test.go': '6b44ed143f50c0d06801dce2b41898df8bbd5b6459dc1d4bccc590bfbe2279c0',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_handoff_crash_iter3901_test.go': 'f4a2a42366e0a78d90ae91b2836f15e6ccf52d7a55ed84e5d80a4a9f69f528d7',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_handoff_fence_iter3892_test.go': 'c35236e24a15e2b5d42e2e619b7857af78629a3d81ad8549c1c9f63fd7c9b635',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_handoff_multiprocess_iter3895_test.go': 'bef7b54f40e037b5bdff565a7dd3934307fe121d89a7e360eb6bcc2c785bc94d',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_handoff_reconcile_iter3883_test.go': '8685d569baeb81796ace705320368dd9f792ae6c9008a96f81354f84f986abd4',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_handoff_reorg_iter3889_test.go': 'fb2f39a9166a541b8c2956a9d8efc612c0d56f6d80c441af601a42574cb46a6f',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_handoff_terminal_iter3886_test.go': 'ade9f30ceb1c8e315a3705111ad19ab5734f682d12e89c443ff7f96e6ea26eab',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_inflight_iter2695_test.go': '5bf0ead5999b41a7ce25a5fa3f707c1d6b39f2f12cd2fa8865dafd7ad7c537fd',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_marker_end_iter2728_test.go': '1f4b64130e26002fd75779617118ddebc47b52ba669a4ea642eff437c5e12c72',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_marker_sentinel_iter2920_test.go': 'bb43201ac41cc38b74495040cda7368703e10ab62e08f6b641d6856e55760985',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_owner_iter2709_test.go': '67e05deacc2541966ff4f27939ed3aad677d25d7f4573b4cffd70676aac90a41',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_pending_chain_iter2781_test.go': 'fe931706b156ec64b334364e1afc9052b4f154a95ffd56e5f2d65a9a8970c9d8',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_receipt_consistency_iter2740_test.go': '881534f686d66263a88c06ac513e637eaf6e064e498ed1dac008f0cdd7fce73a',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_recheck_iter2736_test.go': 'ac32c88779c74b69ee786ef59b9d7478c4fe63dc2557de1df58411f74f2998f7',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_recovery_delete_trigger_iter2931_test.go': '6f0bdf8f7babd98bc52ae49fe3fec190a1f99821b962edf8a85c68af4aa0c5a8',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_recovery_iter2698_test.go': '09cea3e05db7010149ca5c0e19e5a1e420b27ee27ae5cd3ba9525fd4605fc69d',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_recovery_iter2701_test.go': 'cbfd35b6416f39c14889a60f84acfe6b60f04da9a248d512b9a685ca3ccb958e',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_recovery_postdelete_iter3229_test.go': 'ffdff9a417b11263d0e14479f278b21305d927012f4533630a83af6c1467bc87',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_recovery_reconcile_iter3218_test.go': 'e84e403b2477e026ba9cb78b19a024864d07a3d6b29802f70588807839337773',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_recovery_release_iter2705_test.go': '45a8677638864bbf9c1e3ca69b60b4e51d88aac4aff19f54ebccb67fe06e5c3d',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_recovery_release_iter2706_test.go': '4a4b1af7f7eb6668e76cb6cd954dd6472484533b21636a6896dde631dbe7ae23',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_recovery_strict_iter2734_test.go': '3f5913711167f1ca2d5be271dba1591ba66bc836672ebcfd611c6c855e37969d',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_recovery_strict_iter2767_test.go': '602ca3f84c0b8ad631bdfb69e2993578e087f78af5d64f7dc981cbbfad622c90',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_release_commit_failure_iter3225_test.go': '7aa48158eb7db478c4e566a1fa7f081b2c41de7a770dc334d89d85999dda8036',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_release_fence_iter2928_test.go': 'f8000eab48ab831b3c7d49742a9a356620e23e77801e88e82efdccd05bbd64ba',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_release_fence_trigger_iter3226_test.go': 'f44104c3a9b76e3fd0cf82521160b7021c7b705be0df611bd7da5299f6aca915',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_release_head_iter3871_test.go': 'f74678b2ba7e80eebf14d852a4b77d0258515973dc36834c3ee23a658c4092bb',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_release_postdelete_canonical_iter3880_test.go': '581e6c28542d23cf029108f7954dff6bd37b7a5bb8bcdacb80d8a37a21966a5e',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_release_postdelete_chain_iter3877_test.go': 'fe5fb06b10d21fc45850b16fe32492ae912618c36c3e22efed841ce11ab5e8ce',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_reorg_identity_iter2738_test.go': 'cb6e6d8bb87456453d5030fc43635edd79e445a84f57913bd2b52443b0168bc2',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_startup_iter2770_test.go': 'e16b34f69420988a2dddc24c6260193b4155850e947041b635892fc58684f8b9',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_startup_iter2773_test.go': 'fd6996479203ec1ec434a2bdbbecd8c15971d48781bb22e833b1b5d38939111a',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_trigger_crosscheck_iter2921_test.go': 'a4e89ae966a8b27cf9f5de7bffe7c5128e86f992207fa5a7c1317be5e49d7740',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_claim_lifecycle_iter1178_test.go': '2041ee2a6e8408cc17cc74ac37258e71b3a5732ab66b6762855b59029617cd0c',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_disable_version_iter4874_test.go': '9fd2776e831f65becac09236e6145f3a46a2e6b04d5739390d8c055ebccd216f',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_excluded_amount_iter3545_test.go': 'e8f78fe3da109fc3a2b771f5c27449010c3059f266e35c2ed823ace67516bdec',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_journal_e2e_iter1183_test.go': '8eeee0dcf2c6f1f2ed743144222b9766819d2aeea2dca9cbe65cb0d2d3cbf702',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_journal_e2e_iter1184_test.go': 'cc8d5ebda36be68a762e602a2ecfa7d0a43048ef8ba188a037d01c3c084a85bf',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_journal_process_iter1186_test.go': 'c21bca98371307b24e42d643646ca6282cc5488a343cfaa72824613169ed99fd',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_mutation_multiprocess_iter4408_test.go': '306a401c1bd0d085d24a4a9f2b5e04fe76d84fc922fb5d10db3eac5b5dd07423',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_read_failclosed_iter3601_test.go': '730bcfbf3bf09efc034f64cee8bf321b4e5f3063ef7f1ba6a7367ea51ebbc77a',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_reader_integrity_iter3552_test.go': 'ecaa025996dad906353485873be91d1bdc8ec8422dd88b750969f306a0f23782',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_status_failclosed_iter3541_test.go': '0a6e1b20b50a52042f8a94cf6fdce30c2cb3d54806d89c5e140f4e0f47b80de2',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_update_superseded_iter4429_test.go': '5c67e77cf02a2fa0931ce9d27454a7a061893cc5f5bdb52a26eadcac0d30ff58',
 'cmd/scavium-faucet/internal/store/sqlite/canonical_rpc_hash_6488_18_test.go': '9da8e60e9eefba4fdeb2a9671f7d153ccea1043f9e09f25d4da439f44d46012f',
 'cmd/scavium-faucet/internal/store/sqlite/claim_budget_canonical_amount_iter3516_test.go': '15855bbaa69b4489e721867c50cd9d8590c1e312ec3697102d19054a93c9d26e',
 'cmd/scavium-faucet/internal/store/sqlite/claim_budget_corrupt_amount_iter3483_test.go': '800c1f7774b30971d646b16d19c1ba423de9ce762975778fa63c973a2b3a086a',
 'cmd/scavium-faucet/internal/store/sqlite/claim_budget_corrupt_time_iter3522_test.go': 'd6348699afd4db0d995c0371dd27393931b40631db75a0755e3e311e8754331f',
 'cmd/scavium-faucet/internal/store/sqlite/claim_budget_predicate_iter3538_test.go': 'f048c44aeeb05dd34ed918926febd2ef317a474f8af3c182961ebcd315cbeec5',
 'cmd/scavium-faucet/internal/store/sqlite/claim_budget_scope_iter3631_test.go': 'dee61cab7deb45786bcd4cb94011ee03de8781ce3f2044db389aff7e85093e19',
 'cmd/scavium-faucet/internal/store/sqlite/claim_budget_timestamp_precision_iter3519_test.go': '29a5681d494137904fc1077b5f32f285c6f6f2b51734f5faffc13c07366c1553',
 'cmd/scavium-faucet/internal/store/sqlite/claim_budget_timestamp_storage_iter3535_test.go': 'ecf52da62c37d14d28d65fe8bcbb2b7667e69156fcd830202348db935483e8ea',
 'cmd/scavium-faucet/internal/store/sqlite/claim_cancel_multiprocess_iter4252_test.go': '8e4f720ebca47ee367d70a4b723c82e056f47c0855afd80ba5de8705452b06f5',
 'cmd/scavium-faucet/internal/store/sqlite/claim_canonical_campaign_iter3651_test.go': '2d03bbbc207202657b6d67af9e059c9dd9f76ca9f96060ee3d32a4d3d9fce1ae',
 'cmd/scavium-faucet/internal/store/sqlite/claim_canonical_token_iter3641_test.go': '0cc9d7ef28c1e1b2abdd5520c7d1c8e5936eeb3ad93326a0b7a16485991ddf96',
 'cmd/scavium-faucet/internal/store/sqlite/claim_chronology_iter3549_test.go': 'c6eb04714f60f1754146ee2650afb8d354b58fa9c780c96b377ddbeaf121f77b',
 'cmd/scavium-faucet/internal/store/sqlite/claim_control_multiprocess_iter4249_test.go': '3b2b7c25eef4ef7f9c6dae3239805c20da41e8b3074d93771b5a63bf17329ff8',
 'cmd/scavium-faucet/internal/store/sqlite/claim_cross_writer_budget_iter3635_test.go': 'c79464a3b17abb40066878bd0b9ff0c153a89b71efc048677f901b45c11bf3e0',
 'cmd/scavium-faucet/internal/store/sqlite/claim_cross_writer_campaign_iter3638_test.go': '502e0213bc7f3e675c89fc9d696547d31690e65beddef96f9fea2194e4581623',
 'cmd/scavium-faucet/internal/store/sqlite/claim_empty_status_budget_iter3493_test.go': 'b66ea6c15b28df7a78c7719e2caf8e61620c2c27c545515d57ac4c63480c3f51',
 'cmd/scavium-faucet/internal/store/sqlite/claim_future_timestamp_iter3488_test.go': '358a3c30770093007fa92fc5241426c6481065185988ee554a643219825c4f22',
 'cmd/scavium-faucet/internal/store/sqlite/claim_invite_concurrency_iter3644_test.go': 'ed69b8a5440358f0423a31a788c500caeb44ee3bf35d8d12d7b6976098b6f942',
 'cmd/scavium-faucet/internal/store/sqlite/claim_legacy_budget_integrity_iter3480_test.go': 'f58741e0706c07545dd8aea5057b4267b2f61efbb13f81dd4e8b06809d1809e4',
 'cmd/scavium-faucet/internal/store/sqlite/claim_legacy_negative_budget_iter3477_test.go': '2a443effa6669a214eb29315932005daf47796113a5be501d117c0f06590c346',
 'cmd/scavium-faucet/internal/store/sqlite/claim_legacy_window_membership_iter3486_test.go': '7fcf87549362dd12e789b271837fb2a0875ffd60d8b9b782dbc9783333102c02',
 'cmd/scavium-faucet/internal/store/sqlite/claim_status_integrity_iter3508_test.go': 'a4bc41030774a9fbe5c62df8ec0c51fb18d58ab28157db1850e059ee24d20d18',
 'cmd/scavium-faucet/internal/store/sqlite/claim_status_membership_iter3497_test.go': '2191779096ea92a3fbb083615b8a72c9ea51c00b68eea543fd85ed1642b77699',
 'cmd/scavium-faucet/internal/store/sqlite/claim_timeline_integrity_iter3511_test.go': 'd02645c3d06e93d7dc7ecd608e19f306a6be1d83e39415cab0b4cec9c37e4946',
 'cmd/scavium-faucet/internal/store/sqlite/claim_timestamp_boundary_iter3503_test.go': '337cb6e84ed365935adc50339a48451fae3e56716823650bc1c4a635a5aafe63',
 'cmd/scavium-faucet/internal/store/sqlite/claim_token_scope_iter3617_test.go': 'd198d850c3e4a7777cf17d5f1221092606332f55fe76c8fa9c336512c2d7f16a',
 'cmd/scavium-faucet/internal/store/sqlite/confirmed_canonical_lease_boundary_iter2964_test.go': '50d652fac904de60a3240e70c6e1505c7c20199057f5e1f6ead84e5a2c14d95e',
 'cmd/scavium-faucet/internal/store/sqlite/confirmed_canonical_process_iter2951_test.go': '74b3a5654e2d9ccf3b88c2506d5eb5e7d629c42fdbb46cc1eb3084fed87443f7',
 'cmd/scavium-faucet/internal/store/sqlite/confirmed_canonical_rpc_iter2977_test.go': '2eb3c62c15469e70b03830ad26ba9f429598841c5c7c51e88934710104cfc185',
 'cmd/scavium-faucet/internal/store/sqlite/direct_claim_status_iter3572_test.go': 'b5904cad953d8d719f57bd00fa17609ba770c6ef222d9359b49c2294f86e2d99',
 'cmd/scavium-faucet/internal/store/sqlite/exclusive_payout_multiconnection_iter96_test.go': '349a7aeafd001992d426bbc0727424b84d6d8f4f88705d1a392cfc205e293d0d',
 'cmd/scavium-faucet/internal/store/sqlite/extraordinary_receipt_conflict_iter5406_test.go': '4258612e0c08dda38c335ed423f600e3557476de2945173de3ae69a04f41a75c',
 'cmd/scavium-faucet/internal/store/sqlite/historical_policy_evidence_iter3297_test.go': 'f431990a5476ff8c639819dc5276c47e56589c0abb081263d20ed9d79acf1820',
 'cmd/scavium-faucet/internal/store/sqlite/historical_snapshot_amount_iter5520_test.go': 'd44436fc526c2ac437ca6adb5dcead9e9b64f22ba3df4a9f2474c32bc7a1d169',
 'cmd/scavium-faucet/internal/store/sqlite/historical_snapshot_asset_crosshandle_iter5528_test.go': '322b1eee3f4b81ecc327c9161d66a57754b65fee7e67835a57c5542ebe920b79',
 'cmd/scavium-faucet/internal/store/sqlite/historical_snapshot_asset_iter5522_test.go': '97795fd82b0110c0225ff723eb83c415e4a4a7cc0197ae47460ee88bd0918b6c',
 'cmd/scavium-faucet/internal/store/sqlite/historical_snapshot_contract_iter5526_test.go': 'd7bf7c645379251f52467e0d5ae3061b60a80e16c2ff58a64f052982813f558d',
 'cmd/scavium-faucet/internal/store/sqlite/historical_snapshot_crosshandle_iter5523_test.go': 'e2a1c374fd2e5eb0fcd158040e9d4a23d980c57ef9c86c792a4e53719238bac9',
 'cmd/scavium-faucet/internal/store/sqlite/historical_snapshot_decimals_iter5527_test.go': 'b34a494846438708147fa1bd8864e109193abf1f5c5fc3fd9b1c1b542b64bee3',
 'cmd/scavium-faucet/internal/store/sqlite/historical_snapshot_identity_iter5521_test.go': 'a81834b5aad282b9c886f8ffa7a3a872aab06ab4c0f2873ef555305036c7cd1f',
 'cmd/scavium-faucet/internal/store/sqlite/historical_snapshot_native_contract_iter5529_test.go': '0ee03ebe4699070cfde72cba07e96fdc36dd846539f11403b8ba648ce0fad2de',
 'cmd/scavium-faucet/internal/store/sqlite/historical_snapshot_writer_iter5530_test.go': '816beb5b0e4daea01a382d327c0f339e963862af6ba3dfebec4c71e6cc7b50ca',
 'cmd/scavium-faucet/internal/store/sqlite/invitation_admin_iter3648_test.go': '66743f830a46af7582241262590eb8aa35166d48922e53179aefc2d87994b257',
 'cmd/scavium-faucet/internal/store/sqlite/invitation_create_chronology_iter5984_test.go': 'c3cb6ae604d075cb477afcf22a7b954e16182495e3c0e939a8252de4bbff5609',
 'cmd/scavium-faucet/internal/store/sqlite/invitation_create_multiprocess_iter4216_test.go': '6bdbb7fff9c2d6800838f6d3103497b7491f9eb7985d6a4c3a458299c817cb33',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_approval_accounting_iter3568_test.go': '705a395f6d60e9da3f99e2cad3c83c7c9a982aafad7b77d79441ea545f3e3893',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_historical_snapshot_iter3293_test.go': '51719373b3f0ed68cad6b21dfb3de1a7dbcf2e0b2c6cf7dd83c9753f720d954c',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_queued_chronology_iter2857_test.go': '9bad59e1cdab5fd3ea322cbcf16785a8d38d36c616fc320e63f3594f1d0c7594',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_queued_controls_iter2863_test.go': 'e59900acc81abb808d692cf8985a157d3c8127640945c4bc1c50eab056393a88',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_queued_identity_iter2859_test.go': '3ba81e59ad66eea244fd57b29fbec2bd1bbb79b9bc810fa5fa15ee45820e32d0',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_queued_metadata_iter2862_test.go': '8b92089e73c2d20bee1ed21c902c87cb6e42b3a6c651247dc81466f3e1c8d3c4',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_queued_recipient_iter2860_test.go': '4083c1c2b2b9cacb6817fc30ce952bf533433e4ff89fa99950aa5101e229201f',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_queued_token_iter2861_test.go': '845ada8d679e3f54c95f2eab93f783558e4be41fc00124cfca82025b9410ad5f',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_queued_utf8_iter2865_test.go': 'e6f3c51cc8b05e194cc6d5b4d6f9d7db94a3bdd6030e7829428ffd3b75ce7e89',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_reconciliation_iter2797_test.go': '95970dd42236f4ff79a93124ce3f51acfa3c4b6dc3a4144c92c6b413b92e1de8',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_reorg_boundary_iter2801_test.go': 'c0729ff06bb47545ced44f5e39617e808ef1d6df39e2e04b6501c5e709817673',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_reservation_iter2795_test.go': '22fd4e4334217061220143a78a51ca0c2da56354c9d3562036df114257173870',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_signed_reorg_restart_iter2887_test.go': '6f4b4d1025a157a1597838efb8ef141378f62dbf01f755d023d6573b5e95be34',
 'cmd/scavium-faucet/internal/store/sqlite/legacy_unsigned_version_iter2884_test.go': 'e6aec3153f21e2d9d525e6ac97304e34198c82fecb71c64b4e0e3053fc7f99c2',
 'cmd/scavium-faucet/internal/store/sqlite/mode_multiprocess_iter4277_test.go': '89efede6a2beba7247242137574921953c11f401389ee72f66bcc7216dfd11a4',
 'cmd/scavium-faucet/internal/store/sqlite/mode_postcommit_iter4280_test.go': 'be5d25ad1a994a8120de49488c585bf15511f4d5e1917066d64f7d25b132f5f5',
 'cmd/scavium-faucet/internal/store/sqlite/native_defaults_iter2989_test.go': '58ad103257a0eec5136b8e69a25f8eea4e6630b070ba9eaee3ed20e0208d0a7d',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_create_multiprocess_iter4165_test.go': '43eb53207987136525647d3cca8268c99831653e825e313f6fca261a51e7ce03',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_disable_receipt_state_iter5857_test.go': '144ca7d6103678fb0a165f7b3115f3536e0b87259d1771570518587bc7a0b9f8',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_disable_wallet_receipt_iter5861_test.go': 'f96ec226c939e22d9fab572ac2f1cc381e980d925637cce304291a9f6c22c305',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_receipt_audit_iter5869_test.go': '3034d7948c42464f7d0dcc338444ecf8ba3af1fb9cc4c543653ef6b1229b479e',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_receipt_canonical_iter5854_test.go': '7d5363c061015ea804036a5c7eaba2aab1a6af85391a5af77e734c83f5d857dc',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_receipt_state_iter5848_test.go': '7421f83f92d7b487b6e1e4eeeb3f9f6af6a349ebc4d9e9a3a81aeb47873ff81e',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_receipt_verified_iter5859_test.go': '422dae5430f19c1170e1d536ceaf3ebe611d28a2f6e27d840191f697d7586847',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_receipt_wallet_audit_iter5874_test.go': '8f173ca22e09a30a3ea0608c8e419271954d39e9c6c46fb084acfd718ae101df',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_request_key_concurrency_iter4150_test.go': '09fdd974a174ca8ad1fdbe6baed94242388185d4b863406512f4391db91f9463',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_request_key_multiprocess_iter4152_test.go': '3e47a633e5f8e04015d408277f72e8ae5a057d64ed5d6b158f4b132e50d92a4b',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_request_key_reopen_iter4148_test.go': 'e246d2f9da285b7b219442473c2c3e659689ede9b5d87b60ef2a678eff6c80c2',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_snapshot_iter6561_test.go': '4129cd160f7575eafe939e5ba04ad130cc5e97eab19973f455004863f1845dca',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_store_fence_iter5837_test.go': 'ca3b89d3505c49bcde25050dd96ebc00b51984d9862776d2160d0d9cef4e8863',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_wallet_keyed_recovery_iter5842_test.go': '797002b963d3393ca9106f1bd82aa38a1e3088c8d3430c941e3e780cf4b6cf61',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_wallet_receipt_recovery_iter5850_test.go': 'c86c5fadfbac76c8cbabc0a1dee484b841a66a9a69aaa1d1e317c0dbcfc8d2e5',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_wallet_signature_iter5881_test.go': '33ff2f2d8e89cdf4049076b778cd9e7d5eabbbea32b612adc31a728752664473',
 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_wallet_writer_contract_iter5845_test.go': '8dc504c42b0612d1cffafe3a23cce5d5b15e1f03ea360a9725c1cb533b7da5c9',
 'cmd/scavium-faucet/internal/store/sqlite/owner_reopen_replay_iter4108_test.go': 'db3cb06104c5f23bfc7a159177942e24e5dc7ee74cd66774131aaaf042987dca',
 'cmd/scavium-faucet/internal/store/sqlite/persisted_policy_integrity_iter3531_test.go': '83c6266d33172c16611ca30f2f3992fb1e2ee35113566610f5bb7c482ee72edb',
 'cmd/scavium-faucet/internal/store/sqlite/policy_multiprocess_iter4264_test.go': '6eed583eacbc2b474f08df2cd81069e3627474938b1bf95ea6ede0345089182b',
 'cmd/scavium-faucet/internal/store/sqlite/policy_receipt_integrity_iter5931_test.go': '93823f4d15f323a00f51b597f9e32a8858138db01097e3a74e814dd9a811080b',
 'cmd/scavium-faucet/internal/store/sqlite/public_claim_history_6488_27_test.go': 'a19e8ebceb2c3544d64c962b7ad17652482b669c4c964dd8a33de3b9588fd0da',
 'cmd/scavium-faucet/internal/store/sqlite/public_claim_payment_6488_24_test.go': 'e86e4357ef10ccbe3f7e70708fa95a7979d8d81841eae6e959a7b91b0a2f2b9f',
 'cmd/scavium-faucet/internal/store/sqlite/reconciliation_barrier_iter2804_test.go': '93d711b7043da802aec5874e490a2547152a12e137b75c4ba89caa8ff2e6b050',
 'cmd/scavium-faucet/internal/store/sqlite/reconciliation_batch_future_audit_iter1393_test.go': 'd5d21e942d78585eb3aef839cc6f41c5f36c5bf5d66e5920263381262bcb6819',
 'cmd/scavium-faucet/internal/store/sqlite/reconciliation_multiprocess_iter2913_test.go': '5ec65c50495f97f17fdea495fe7c6e04109afd98c96aa31948c29bce9737bac0',
 'cmd/scavium-faucet/internal/store/sqlite/reconciliation_proof_signed_identity_iter1388_test.go': '6788394d02a4a51604f4fee30c6e1df52f06d466816316bedfe0be539bd4bd00',
 'cmd/scavium-faucet/internal/store/sqlite/reconciliation_sigkill_takeover_iter1859_test.go': 'cfec65c8317c43ecb6aaf4647e59d61b0214ec690abb2afe2ee10f06fc1ec86f',
 'cmd/scavium-faucet/internal/store/sqlite/recovery_readonly_6412_test.go': '57a503b4316add444acb09c53820c1c8d00c7ab0896012b64d7048115c5cad7a',
 'cmd/scavium-faucet/internal/store/sqlite/registration_review_multiprocess_iter4312_test.go': 'e43bd2bad1b933c10ad1dacf5b26dbc1af467bbd98257ac1ef75079556181c7d',
 'cmd/scavium-faucet/internal/store/sqlite/sender_ack_cancellation_iter2471_test.go': '67c5a4f504c54ece53b58bfbdb0915444765cc8e503eb033f3953e53e51a4c60',
 'cmd/scavium-faucet/internal/store/sqlite/sender_inflight_rpc_iter2683_test.go': '427e6611405a5c7df43ef111ac33a934cec761511c712829bafa522ec586a817',
 'cmd/scavium-faucet/internal/store/sqlite/sender_parallel_journal_iter2679_test.go': '7930361d5a394f057f4e0e6fc94f727dd6c233287533ea26a220468d9a58ae80',
 'cmd/scavium-faucet/internal/store/sqlite/sender_rpc_ack_iter2983_test.go': 'c9dc04672b83d90214729be38c8ad6013063c8671738a1606a0497209ee661e1',
 'cmd/scavium-faucet/internal/store/sqlite/sender_same_claim_iter2681_test.go': '07e8629b8eac38ed11b4afdef98a9f16561084d27849745ae813b00e1169ca65',
 'cmd/scavium-faucet/internal/store/sqlite/sender_sigkill_broadcast_iter2458_test.go': 'fdcbd3d06fbd9ae1263e474251a2d14a1ba97162b9db4ffb1809be8a24be26a9',
 'cmd/scavium-faucet/internal/store/sqlite/sender_sqlite_ambiguous_iter2454_test.go': '679c7c5b3fe6c3b6b47235736372e0bc4f421dc81ed3598a5372d04b30b70ab5',
 'cmd/scavium-faucet/internal/store/sqlite/sender_sqlite_multiprocess_iter2456_test.go': '18303593044271270576d7bc585a112d5e7d4d31bec1a2249584c674df2f5f61',
 'cmd/scavium-faucet/internal/store/sqlite/signed_and_approval_replace_iter6098_test.go': '61987c19801f8d2b6de18feb879e9c5114de38f16f1191c9fc11cee5e0ced788',
 'cmd/scavium-faucet/internal/store/sqlite/signed_attempt_lookup_iter654_test.go': '342e685fede1e0249d8b370553e77fc4f0164d3f5eda04e53a9086f25574f6dc',
 'cmd/scavium-faucet/internal/store/sqlite/signed_broadcast_authorization_iter2685_test.go': 'b03e7dd8f30acb5ea83e99d3f4fc026b2220e79cb7099700e464ad9d87fddb3e',
 'cmd/scavium-faucet/internal/store/sqlite/signed_broadcast_canonical_iter2694_test.go': 'd95a6059d63f34321acc8bbfe5b94ebc5b4eaad8c695e31885f00a56d5aaee90',
 'cmd/scavium-faucet/internal/store/sqlite/signed_broadcast_identity_iter2690_test.go': '2a38eed999039988eae0615e2941aac1c31e82c467c4016529f6eb03c2dcc8be',
 'cmd/scavium-faucet/internal/store/sqlite/signed_broadcast_integrity_iter2687_test.go': 'd14f64c5a519b910fc754b8583df3e142074b0fa25f5d6790ef414dfb163a5de',
 'cmd/scavium-faucet/internal/store/sqlite/signed_broadcast_types_iter2693_test.go': '7c68bc05d21da89b6abdd670efb540cad6690087e403378cb0a6b3cb96780b5b',
 'cmd/scavium-faucet/internal/store/sqlite/signed_economic_immutable_iter2584_test.go': '8a381c4ea4adab17bdfe9d5740c038401acc6e6a1cfcf50bfb662506d2b10f95',
 'cmd/scavium-faucet/internal/store/sqlite/signed_insert_fences_iter2591_test.go': 'a7c019f2c0836fc3b2b028217086a9973ddd1ce6c4c83b99bd013b3c470ab23a',
 'cmd/scavium-faucet/internal/store/sqlite/signed_journal_immutable_iter2586_test.go': 'c59f2d20d6f021f72154fb2863a73ca1a20549521f412b4eb84fa2e36479054c',
 'cmd/scavium-faucet/internal/store/sqlite/signed_prepare_cancel_iter2460_test.go': '2587f063534c6ee01ce08f9bab66f15929744e6976abfca39ef0e6caff9b9742',
 'cmd/scavium-faucet/internal/store/sqlite/signed_prepare_postcommit_iter2463_test.go': '58b2be2bc6c340f4ccbe93f1f9f48b3a2fcd1f46c413baf39cf55687c34efd44',
 'cmd/scavium-faucet/internal/store/sqlite/signed_prepare_sigkill_iter2462_test.go': '5703b6a616884f4dab2687e26a95bccdc963e8fb7e5aae90f2b519c434de172c',
 'cmd/scavium-faucet/internal/store/sqlite/signed_replace_conflicts_iter6101_test.go': '5b6b759db5da4f322a3fdcceb4405f90ae51565c3873d64617622a08901dce0e',
 'cmd/scavium-faucet/internal/store/sqlite/signed_reservation_version_iter2582_test.go': 'b3cee85832746e871537c1ed710837a72aebc9de5801851590be76db534d39cd',
 'cmd/scavium-faucet/internal/store/sqlite/signed_resolution_chronology_iter2594_test.go': '057916f378575e1d642decb3a91c10d657c2e172c0e9f61900d4c40ad3b26ea3',
 'cmd/scavium-faucet/internal/store/sqlite/signed_resolution_monotonic_iter2589_test.go': '344f3ee17c4b19a4c91ccc330c42709836f7731c8fa4f055691a2b7f2bb99956',
 'cmd/scavium-faucet/internal/store/sqlite/stranded_reservations_iter114_test.go': '21649d1c03f5248009a8b2f911699d49a92b25d3022ddc087f2cb684335b272e',
 'cmd/scavium-faucet/internal/store/sqlite/terminal_chronology_cross_handle_iter2036_test.go': 'fb6cc4043813ffc76bf23940dddb3075f97197e736668c4d622fc17467d8e384',
 'cmd/scavium-faucet/internal/store/sqlite/terminal_claim_cross_handle_iter2039_test.go': '732bffd38c59d5e5b6b3b70666e597a9771b8c01355d2a8002168ea805ee506a',
 'cmd/scavium-faucet/internal/store/sqlite/terminal_observed_cross_handle_iter2031_test.go': '05a85e764d0093ead2ccbec8f578954b909e30cc328511d38629ea0384d873bc',
 'cmd/scavium-faucet/internal/store/sqlite/token_create_chronology_iter5983_test.go': 'e13b9bbcbbdf5f691fdc7442ccad686c8e88499b0db140463948a4ebaa346bc9',
 'cmd/scavium-faucet/internal/store/sqlite/token_create_multiprocess_iter4210_test.go': '3b4d41317790a975b55d3dcacff43dc5de337a9334a23e081b3c63366b31440d',
 'cmd/scavium-faucet/internal/store/sqlite/token_disable_multiprocess_iter4188_test.go': '6f19add309c92a1567f0dce99d5c8918dc5c80f434656e395c6aede3b1945fcb',
 'cmd/scavium-faucet/internal/store/sqlite/token_update_multiprocess_iter4202_test.go': 'a2adfa8f56b00f2ee6d81ae51f3674ea19a619f5cb8c3500751cdcdc377460b2',
 'cmd/scavium-faucet/internal/store/sqlite/usage_status_integrity_iter3528_test.go': '46225fc4f092fce7a74f88202d69013835b9a913f7d8502d6dbb6debf3142bc6',
 'cmd/scavium-faucet/internal/store/sqlite/wallet_busy_probe_iter6560_test.go': '156585fa456de8a8671bbd37f2d5943bc012d5e706b58e6a8607d00253af3298',
 'cmd/scavium-faucet/internal/store/sqlite/wallet_challenge_atomic_update_iter6559_test.go': 'e5b5ea02a252c23fc22682328df3705a83a7ff471d7a50958f6529c55dacbd97',
 'cmd/scavium-faucet/internal/store/sqlite/wallet_legacy_crosshandle_iter5751_test.go': 'a9d2633bb8178b56fdf8d7d4576fb919ecc6f6d13af272c87ddecac5a2f702cb',
 'cmd/scavium-faucet/internal/store/sqlite/watcher_fixture_compat_iter666_test.go': 'eaf13a5efdbcdb1a812a8f6323c4f7678b6adc61a1e3aa55daaa38f6d44f13b3',
 'cmd/scavium-faucet/internal/store/sqlite/watcher_journal_hash_iter648_test.go': '9df7b1923e1255c1e1aec6329f16c763289aeab655fd4fcc9159d3a12b9d7421',
 'cmd/scavium-faucet/internal/store/sqlite/watcher_journal_metadata_iter657_test.go': 'cfab8c98094f1f1353968b8d2286af1a080c710520b9a8464406cf0863afcca1',
 'cmd/scavium-faucet/internal/store/sqlite/watcher_receipt_bound_iter642_test.go': '7a1298e9e985abb93d009bf7519e920a043cf8857d49cb4fcc4f55f11dcb6d3a',
 'cmd/scavium-faucet/internal/store/sqlite/watcher_restart_inventory_iter636_test.go': '0f42b4f6eb6ee75f3d63f3ee69f3ce9312ef3a03d095670bfd265776ff3c91f2',
 'cmd/scavium-faucet/internal/store/sqlite/watcher_signed_payload_iter663_test.go': 'e278de8c494d021822cac7baf2c52b4ba801e774a41982cd4771cf98ecb217ff',
 'cmd/scavium-faucet/internal/store/sqlite/watcher_temporal_integrity_iter660_test.go': 'aecc7ab6fabc8950885facedbce3a62ec4cef7aa619cfdac262cb23a658ad710',
 'cmd/scavium-faucet/internal/store/sqlite/watcher_terminal_extra_rows_iter645_test.go': '7b7893f2ac28de43d2df306e6248b69594e00c55fc51cea61e21cbbe1e763854',
 'cmd/scavium-faucet/internal/store/sqlite/watcher_terminal_journal_iter639_test.go': '0cba98ceff6377868b0e3024d13efc73a7154843626e9b22b0880da91e6e39b9',
 'cmd/scavium-faucet/internal/store/sqlite/watcher_unresolved_sent_iter651_test.go': 'f6e749bdd1360c952fbc94d81ae79b21c6d92e9dfa567c3af3cde88bb886c668',
 'cmd/scavium-faucet/internal/store/sqlite/worker_ack_commit_boundary_iter3844_test.go': '5196f831a909a9c9d0854fa4a4d0be5ca529e7af0e7745251461ded7e5d75902',
 'cmd/scavium-faucet/internal/store/sqlite/worker_ack_precommit_iter3847_test.go': '9477760fcc3a392ff27e9e23b5fa07f8c922b823b2876af1e28d950f2da2a396',
 'cmd/scavium-faucet/internal/store/sqlite/worker_ack_restart_iter3850_test.go': 'e6bf1c7ed66b2c8624a867c56541c36197fdd90487f2d40b8e6692f9540f3cd1',
 'cmd/scavium-faucet/internal/store/sqlite/worker_rpc_endtoend_iter2986_test.go': '77a1eb6837cf5f164e7474947f80170de57384be9c01de67f3950efa8cf33b71',
 'cmd/scavium-faucet/internal/store/sqlite/worker_rpc_fenced_acceptance_iter3268_test.go': '0306d916bd7b64271747ee05d362ea317d70d56c4c863276315185cf5c28e399',
 'cmd/scavium-faucet/internal/store/sqlite/worker_rpc_multiprocess_iter3272_test.go': '4f58ea4cf99958e0983452db771250f4056f9723175ff2479f867bcd82612a94',
 'cmd/scavium-faucet/internal/store/sqlite/worker_rpc_reconcile_restart_iter3215_test.go': '8935644b7598581acb61c44a322b7ff455e4b34cc3ec82b92044a91b63d4e097',
 'cmd/scavium-faucet/internal/store/sqlite/worker_rpc_sender_sigkill_iter3284_test.go': '24671445ee918a11a56ec71a026a024f69ef566409580819b22872d238857975',
 'cmd/scavium-faucet/internal/store/sqlite/worker_watcher_http_iter3002_test.go': 'f4cd4416ccdb71faa47bafd417901fd1811e95a0c8ced2bf7b83d73b5b7ab7ed',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6177_test.go': '55af3e705e2f41dc8590b81ad25ecea022242b23e793599930fb86b6ab90939f',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6179_test.go': 'fa5fdeb73876d4e728c5cab525686bb6fd5db4f3514de66f6f0aa24ecbcc128c',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6183_test.go': '5483354763be352053a8715825896828ee352ffabffbe7f97f2e2a0d6bfaef1c',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6188_test.go': 'a9b34e26e0d23596342a087d3681acdc17df3cc4772e97f5405712ecaa3076ca',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6189_test.go': 'f43e82b809dfbe98dafbab20c5464654f99fbf4c5e8c3992ad0da7ca7e8072c9',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6193_test.go': '1e4109187b934fe226160613ee755439a98f638a8218e8f66310c0ea98c8ad09',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6195_test.go': '54fca136214f34b2cafe7bc83ff04c4d86c0b6f91b099126b72db7fe4193feb2',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6206_test.go': '68c5d6b569e222df8203734cd9d9dc1519568bdb825cf9a57ea5afe8be23e933',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6209_test.go': '26ec4113da342c5ec1b2ade1d5ccf3bfd8850a367ca9bf8309b7c77afca3fda1',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6217_test.go': 'fd111048531751ab3c058d9f70aa4812ed913311f4e1ed2bf0f152c4b96be07c',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6220_test.go': 'f3bcd1319cfc73702cbf21565de653f0cbb65f932f5c78808ad42eac4fde62af',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6232_test.go': 'c0ba9c78b5ed8ae5a190829043ddced0436acf1c7fe0221810d63a724253ecf5',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6303_test.go': 'e630b7ecac4015394ed5d53c00700949eeff4d60a0e7f57d296f06dc934fccd3',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_iter6316_test.go': '1839054978ce1d7bce14d2799b7f889f61f78dcec1fd37aa8567f8e2b6630058',
 'cmd/scavium-faucet/maintenance/abuse-ip-normalize/main_test.go': '5075e3bcbf1e1eec81cffa82728ee179d50d4e7e91191a7f5ac1a96ba1ff0e02',
 'cmd/scavium-faucet/maintenance/accounting-reconcile/main_test.go': 'a196f2892e8fc2169676e6f89ff72c3c8e7e8ef8ab00051b862880da53975115',
 'cmd/scavium-faucet/maintenance/recovery-inspect/main_6411_test.go': 'c047ae0f252184c8f7f0cdb8084857a28ff9c3e54f0d26b1b6caa6970c4a825d',
 'cmd/scavium-faucet/maintenance/recovery-inspect/main_6414_test.go': '96fc6fa4646fed2822d1c0da1a2914a266d348d762f95d4e5d93b0d1fb5376ea',
 'cmd/scavium-faucet/maintenance/recovery-inspect/rpc_observation_6417_test.go': '8886f30c22149695f08282f1c40ca4a944f02fc13612c8068f84fe2f74afc734',
 'cmd/scavium-faucet/maintenance/sending-quarantine/operator_quarantine_6488_16_test.go': 'c6ae976e3d99b14c699fa69c31b509bac10acbb6a7c0c972bccb3573d9d5d1dd',
 'cmd/scavium-faucet/maintenance/staging-acceptance/main_test.go': 'd67655335fbc0add0f23f4de2355d7339779ded572702abf20fd30247aca667e',
 'cmd/scavium-faucet/receipt/receipt_iter5382_test.go': '5ca5076c7c1dc5425869d250fc5eb3a7aca9282ad31226cf59f9a3e12a25a160',
 'cmd/scavium-faucet/recover/hardlink_iter5329_linux_test.go': '4e515a2e004a896812433240f3332009c2e9dabbf603eabc1c276e9d74c90be9',
 'cmd/scavium-faucet/recover/identity_iter5282_test.go': 'caea1832c9f729997716e561bc02e50d4e2d964b2dc3b13cb7d545def2b21808',
 'cmd/scavium-faucet/recover/main_test.go': '25b69c7d39b887a497a0f5f83b7c5cbcaf1a43bc87fbb70820eb4c57ab2a04c9',
 'cmd/scavium-faucet/recover/operator_inputs_iter5290_test.go': '2163a810418f59c11602b01e0ec0b0cbc639fa61528f736a7b921626f6b1c136',
 'cmd/scavium-faucet/recover/populated_iter5274_test.go': '36ad855424d61af26d262cd728db61fcbf28ba29fc06fa9bd7e0307cb3a9e1a1',
 'cmd/scavium-faucet/recover/preflight_iter5279_test.go': 'ebde856d97cb4f49581762f8f3cd35bb1c3eb300d5099b1fca5c5cb31ccb1e8b',
 'cmd/scavium-faucet/recover/published_genesis_6565_test.go': 'b088edc7d74bd61e6c93a43b9141ec0cb28703d6fd29c0e139c4a65379aaced5'}
NEW_FILES = set(['cmd/scavium-faucet/internal/store/sqlite/campaign_lifecycle_funding_iter6569_6_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/fresh_durable_fixture_iter6569_6_test.go',
 'cmd/scavium-faucet/internal/testfixture/schema_6569_6.go',
 'cmd/scavium-faucet/internal/testfixture/schema_6569_6_test.go',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_AUDITORIA_SUITE_GENERAL_Corte6569.6.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.6.json',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6569.6.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6569.6.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6569.6.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6569.6.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_REVISION_FIXTURES_Corte6569.6.json',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6569.6.log',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6569.6.md',
 'docs/scavium-faucet/evidence-6569.6/general_quiet.command.json',
 'docs/scavium-faucet/evidence-6569.6/general_quiet.log',
 'docs/scavium-faucet/evidence-6569.6/general_quiet.result.json',
 'docs/scavium-faucet/evidence-6569.6/general_quiet.stderr.log',
 'docs/scavium-faucet/evidence-6569.6/gofmt_review.json',
 'docs/scavium-faucet/evidence-6569.6/independent_shared_production_graph.json',
 'docs/scavium-faucet/evidence-6569.6/independent_shared_production_scope.json',
 'docs/scavium-faucet/evidence-6569.6/independent_sqlite_ast_review.json',
 'docs/scavium-faucet/evidence-6569.6/independent_sqlite_historical_review.json',
 'docs/scavium-faucet/evidence-6569.6/independent_sqlite_historical_review.md',
 'docs/scavium-faucet/evidence-6569.6/legacy_focal_quiet.log',
 'docs/scavium-faucet/evidence-6569.6/legacy_focal_verbose.log',
 'docs/scavium-faucet/evidence-6569.6/nginx_environment.json',
 'docs/scavium-faucet/evidence-6569.6/nginx_real_focal.summary.json',
 'docs/scavium-faucet/evidence-6569.6/non_sqlite_integral_first.summary.json',
 'docs/scavium-faucet/evidence-6569.6/other_changes.json',
 'docs/scavium-faucet/evidence-6569.6/other_fixtures_focal.log',
 'docs/scavium-faucet/evidence-6569.6/other_focal_results.json',
 'docs/scavium-faucet/evidence-6569.6/python_runner_warnings.log',
 'docs/scavium-faucet/evidence-6569.6/runner_review_results.json',
 'docs/scavium-faucet/evidence-6569.6/shared_ast_review.json',
 'docs/scavium-faucet/evidence-6569.6/shared_changes.json',
 'docs/scavium-faucet/evidence-6569.6/sqlite_baseline_failures.summary.json',
 'docs/scavium-faucet/evidence-6569.6/sqlite_changes.json',
 'docs/scavium-faucet/evidence-6569.6/sqlite_fixture_benchmark/summary.json',
 'docs/scavium-faucet/evidence-6569.6/sqlite_historical_focal.summary.json',
 'docs/scavium-faucet/evidence-6569.6/sqlite_integral_first.summary.json',
 'docs/scavium-faucet/evidence-6569.6/sqlite_legacy_skips_final_results.json',
 'docs/scavium-faucet/evidence-6569.6/warnings_mapping_review.json',
 'scripts/check-impl26-functional-6569.6.sh',
 'scripts/impl26/focused_go_selection_6569_6.json',
 'scripts/impl26/run_go_integral_6569_6.py',
 'scripts/impl26/test_run_go_integral_6569_6.py',
 'scripts/impl26/test_verify_impl26_delivery_6569_6.py',
 'scripts/impl26/test_verify_warnings_6569_6.py',
 'scripts/impl26/verify_impl26_delivery_6569_6.py',
 'scripts/impl26/verify_warnings_6569_6.py',
 'scripts/impl26/warnings_inventory_6569_6.json'])
MODIFIED = set(EXPECTED_ORIGINAL_SHA)
REQUIRED = MODIFIED | NEW_FILES | {AUDIT} | {
    ARCHIVE_PREFIX + name + ".original.txt" for name in MODIFIED
}


class IntegrityError(Exception):
    def __init__(self, condition, path=None, expected=None, actual=None):
        self.details = {"condition": condition}
        if path is not None:
            self.details["path"] = path
        if expected is not None:
            self.details["expected_sha256"] = expected
        if actual is not None:
            self.details["actual_sha256"] = actual
        super().__init__(json.dumps(self.details, sort_keys=True))


def require(condition, reason, path=None):
    if not condition:
        raise IntegrityError(reason, path)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def relative_name(name):
    require(isinstance(name, str) and bool(name) and
            re.fullmatch(r"[A-Za-z0-9_./-]+", name) is not None and
            not name.startswith("/") and
            all(part not in ("", ".", "..") for part in name.split("/")),
            "invalid_relative_path", name if isinstance(name, str) else None)
    return name


def safe(root, name):
    relative_name(name)
    path = root
    for component in name.split("/"):
        path = path / component
        require(not path.is_symlink(), "symlink_forbidden", name)
    require(path.is_file(), "file_missing", name)
    require(path.resolve().is_relative_to(root), "path_outside_repository", name)
    return path


def check_sha(root, name, expected):
    actual = digest(safe(root, name).read_bytes())
    if actual != expected:
        raise IntegrityError("sha256_mismatch", name, expected, actual)
    return actual


def archive_name(name):
    return ARCHIVE_PREFIX + name + ".original.txt"


def unique_pairs(items):
    result = {}
    for key, value in items:
        require(key not in result, "duplicate_json_key", DELTA)
        result[key] = value
    return result


def read_manifest(root):
    path = safe(root, MANIFEST)
    require(path.stat().st_size <= 1024 * 1024, "manifest_oversize", MANIFEST)
    values = {}
    for line in path.read_text("utf-8").splitlines():
        if not line.strip() or line.startswith("#"):
            continue
        match = re.fullmatch(r"([0-9a-f]{64})  (scavium-netgen/[A-Za-z0-9_./-]+)", line)
        require(match is not None, "manifest_invalid", MANIFEST)
        expected, prefixed = match.groups()
        name = relative_name(prefixed.removeprefix("scavium-netgen/"))
        require(prefixed not in values, "manifest_duplicate", MANIFEST)
        require(name in REQUIRED, "manifest_extra", name)
        values[prefixed] = expected
    require(set(values) == {"scavium-netgen/" + path for path in REQUIRED},
            "manifest_incomplete", MANIFEST)
    return values


def historical_names(root):
    return previous.all_verification_names(root)


def all_verification_names(root):
    return historical_names(root) | REQUIRED | {MANIFEST}


def copy_history(root, destination):
    # No hardlinks: a cross-filesystem replay and its mutations cannot affect
    # the operator's current files. Only the exact verifier inventory is copied.
    for name in sorted(historical_names(root)):
        source = safe(root, archive_name(name) if name in MODIFIED else name)
        target = destination / name
        target.parent.mkdir(parents=True, exist_ok=True)
        if name == AUDIT:
            with source.open("rb") as inp, target.open("wb") as out:
                out.write(inp.read(OLD_AUDIT_BYTES))
        else:
            shutil.copyfile(source, target)


def read_delta(root):
    path = safe(root, DELTA)
    require(path.stat().st_size <= 1024 * 1024, "delta_oversize", DELTA)
    try:
        delta = json.loads(path.read_text("utf-8"), object_pairs_hook=unique_pairs)
    except (ValueError, UnicodeError) as error:
        raise IntegrityError("delta_json_invalid", DELTA) from error
    require(isinstance(delta, dict) and set(delta) == {
        "cut", "base", "base_manifest_sha256", "base_audit_bytes",
        "base_audit_sha256", "changed", "new_files",
    }, "delta_fields_invalid", DELTA)
    return delta


def verify(root=ROOT):
    root = Path(root).resolve()
    require(root.is_dir(), "repository_missing")
    require(INVENTORY_SEALED and bool(EXPECTED_ORIGINAL_SHA) and bool(NEW_FILES),
            "delivery_inventory_not_sealed")
    require(MODIFIED == set(EXPECTED_ORIGINAL_SHA), "unexpected_modified_scope")
    manifest = read_manifest(root)
    for prefixed, expected in sorted(manifest.items()):
        check_sha(root, prefixed.removeprefix("scavium-netgen/"), expected)
    check_sha(root, OLD_MANIFEST, OLD_MANIFEST_SHA)
    for name, expected in sorted(EXPECTED_ORIGINAL_SHA.items()):
        check_sha(root, archive_name(name), expected)
        require(safe(root, name).read_bytes() != safe(root, archive_name(name)).read_bytes(),
                "changed_file_unchanged", name)
    delta = read_delta(root)
    require(delta["cut"] == CUT and delta["base"] == "6569.5" and
            delta["base_manifest_sha256"] == OLD_MANIFEST_SHA and
            delta["base_audit_sha256"] == OLD_AUDIT_SHA and
            type(delta["base_audit_bytes"]) is int and
            delta["base_audit_bytes"] == OLD_AUDIT_BYTES,
            "delta_history_invalid", DELTA)
    require(isinstance(delta["changed"], dict) and
            set(delta["changed"]) == MODIFIED and
            delta["new_files"] == sorted(NEW_FILES), "delta_files_invalid", DELTA)
    for name, original in sorted(EXPECTED_ORIGINAL_SHA.items()):
        require(delta["changed"][name] == {
            "previous": original,
            "current": manifest["scavium-netgen/" + name],
            "archive": archive_name(name),
        }, "delta_changed_invalid", name)
    with safe(root, AUDIT).open("rb") as file:
        prefix = file.read(OLD_AUDIT_BYTES)
        suffix = file.read()
    require(len(prefix) == OLD_AUDIT_BYTES and digest(prefix) == OLD_AUDIT_SHA,
            "audit_history_mutated", AUDIT)
    require(suffix.startswith(b"\n\n## Corte 6569.6"), "audit_append_missing", AUDIT)
    with tempfile.TemporaryDirectory(prefix="scavium-6569.6-replay-") as temp:
        history = Path(temp) / "scavium-netgen"
        history.mkdir()
        copy_history(root, history)
        result = previous.verify(history)
        require(result.get("status") == "PASS" and
                result.get("historical_6569_4_shadow") == "PASS" and
                result.get("historical_chain") == "PASS",
                "historical_6569_5_replay_failed")
    return {
        "cut": CUT, "status": "PASS", "verified_files": len(manifest),
        "historical_6569_5_shadow": "PASS", "historical_audit_prefix": "PASS",
        "historical_chain": "PASS", "hardlinks_used": False,
        "cross_filesystem_safe": True, "remote_side_effects": False,
        "operator_go_timeout_default": "1800s",
        "operator_go_build_timeout_default": "600s",
        "go_timeout_scope": "all_tests_in_one_package",
        "payload_scope": "test_fixtures_legacy_doubles_and_complete_suite_tooling",
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6569.6", action="store_true", required=True)
    parser.add_argument("--repo", default=str(ROOT))
    args = parser.parse_args(argv)
    try:
        result = verify(args.repo)
        code = 0
    except IntegrityError as error:
        result = {"cut": CUT, "status": "FAIL", "diagnostic": error.details,
                  "remote_side_effects": False}
        code = 1
    except Exception:
        result = {"cut": CUT, "status": "FAIL",
                  "diagnostic": {"condition": "historical_or_delivery_verification_failed"},
                  "remote_side_effects": False}
        code = 1
    print(json.dumps(result, sort_keys=True, indent=2))
    return code


if __name__ == "__main__":
    raise SystemExit(main())
