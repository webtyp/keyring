| Test | Rule |
|---|---|
| [TestFindModulePathFindsOwnGoMod](../auto/module_test.go) | FindModulePath finds own go.mod |
| [TestFindModulePathNotFound](../auto/module_test.go) | FindModulePath returns error when go.mod not found |
| [TestFindModulePathWalksUpFromSubdir](../auto/module_test.go) | FindModulePath walks up from subdirectory |
| [TestOpenForModuleUsesModulePath](../auto/module_test.go) | OpenForModule uses module path |
| [TestEncodeDecodeValue](../darwin/encoding_test.go) | Darwin keychain value encoding round-trip |
| [TestQuote](../darwin/encoding_test.go) | Darwin keychain value quoting |
| [TestValidateCommandLength](../darwin/encoding_test.go) | Darwin command length validation |
| [TestEnsureManualInstallMessageWhenAllFail](../linux/ensure_test.go) | Linux ensure manual install message when all fail |
| [TestEnsureOrderAndSuccess](../linux/ensure_test.go) | Linux ensure order and success |
| [TestAutoDropInSignatures](../tests/keyring_test.go) | auto drop-in signatures match core keyring |
| [TestBackendWithoutEnsurerYieldsErrUnavailable](../tests/keyring_test.go) | backend without ensurer yields ErrUnavailable |
| [TestConformanceMem](../tests/keyring_test.go) | in-memory backend passes conformance |
| [TestEnsureNeverRunsWhenProbeSucceeds](../tests/keyring_test.go) | ensure never runs when probe succeeds |
| [TestEnsureRunsWhenProbeFails](../tests/keyring_test.go) | ensure runs when probe fails |
| [TestMachineWithoutCredentialStoreIsUnavailable](../linux/unavailable_test.go) | on a D-Bus without the secrets service (a CI runner) or that does not answer, every call says ErrUnavailable |
| [TestFallback](../tests/keyring_test.go) | fallback behavior |
| [TestIndependentProviders](../tests/keyring_test.go) | independent providers do not share state |
| [TestNilProvider](../tests/keyring_test.go) | nil provider is rejected |
| [TestOpenKeyringNeverProbes](../tests/keyring_test.go) | OpenKeyring never probes backend |
| [TestCredName](../windows/credname_test.go) | Windows credential name formatting |
| [TestMatchesPrefix](../windows/credname_test.go) | Windows credential prefix matching |
| [TestValidateTargetAndBlob](../windows/credname_test.go) | Windows target and blob validation |
| [TestSealer_SealsAndOpens](../tests/sealer_wasm_test.go) | what one sealer seals, it opens; the sealed bytes do not contain the plain text |
| [TestSealer_OnePerName](../tests/sealer_wasm_test.go) | two people never share a key: what one seals, the other cannot open |
| [TestSealer_ReopenedKeepsTheKey](../tests/sealer_wasm_test.go) | reopening the same sealer name keeps the same data key |
| [TestSealer_DestroyedCannotOpen](../tests/sealer_wasm_test.go) | destroying a sealer deletes its key; a new sealer of the same name cannot open old data |
| [TestSealer_NameRequired](../tests/sealer_wasm_test.go) | OpenSealer and DestroySealer require a non-empty name |
| [TestSealer_ShortValue](../tests/sealer_wasm_test.go) | opening a value shorter than nonce + tag fails with ErrSealedShort |
| [TestSealer_HasSealerAfterOpenAndDestroy](../tests/sealer_wasm_test.go) | HasSealer reports false before OpenSealer, true after, false after DestroySealer |
| [TestSealer_HasSealerRequiresName](../tests/sealer_wasm_test.go) | HasSealer requires a non-empty name |
