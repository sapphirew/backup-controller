# BackupVault Examples

This directory contains example BackupVault manifests.

## Examples

| File | Description |
|------|-------------|
| `basic-vault.yaml` | Simple vault with default encryption |
| `encrypted-vault.yaml` | Vault with customer-managed KMS encryption |

## Usage

```bash
# Create a basic vault
kubectl apply -f basic-vault.yaml

# Check status
kubectl get backupvault basic-vault

# View details
kubectl describe backupvault basic-vault
```

## Notes

- `backupVaultName` is immutable after creation
- `encryptionKeyARN` is immutable after creation
- If no KMS key is specified, AWS Backup uses the default service key
