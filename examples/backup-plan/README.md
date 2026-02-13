# BackupPlan Examples

This directory contains example BackupPlan manifests.

## Examples

| File | Description |
|------|-------------|
| `daily-backup-plan.yaml` | Simple daily backup with 30-day retention |
| `weekly-with-cold-storage.yaml` | Weekly backup with cold storage transition |
| `cross-region-copy.yaml` | Daily backup with cross-region copy for DR |
| `continuous-backup.yaml` | Continuous backup for point-in-time recovery |

## Usage

```bash
# Create a backup vault first
kubectl apply -f ../backup-vault/basic-vault.yaml

# Create a backup plan
kubectl apply -f daily-backup-plan.yaml

# Check status
kubectl get backupplan daily-backup-plan

# View details including plan ID
kubectl describe backupplan daily-backup-plan
```

## Schedule Expression Format

AWS Backup uses cron expressions in the format:
```
cron(minutes hours day-of-month month day-of-week year)
```

Examples:
- `cron(0 5 ? * * *)` - Daily at 5:00 AM UTC
- `cron(0 2 ? * SUN *)` - Every Sunday at 2:00 AM UTC
- `cron(0 0 1 * ? *)` - First day of every month at midnight

## Lifecycle Rules

- `deleteAfterDays`: Days before the recovery point is deleted
- `moveToColdStorageAfterDays`: Days before transition to cold storage
- Cold storage requires minimum 90-day retention after transition

## Notes

- BackupPlans can be updated after creation
- Each update creates a new version (tracked in `status.versionID`)
- Ensure target vault exists before creating the plan
