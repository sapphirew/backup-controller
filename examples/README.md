# AWS Backup Controller Examples

This directory contains example manifests for the AWS Backup ACK Controller.

## Directory Structure

```
examples/
├── backup-vault/           # BackupVault examples
│   ├── basic-vault.yaml
│   └── encrypted-vault.yaml
├── backup-plan/            # BackupPlan examples
│   ├── daily-backup-plan.yaml
│   ├── weekly-with-cold-storage.yaml
│   ├── cross-region-copy.yaml
│   └── continuous-backup.yaml
├── backup-selection/       # BackupSelection examples
│   ├── resource-arns.yaml
│   ├── tag-based.yaml
│   ├── advanced-conditions.yaml
│   └── with-plan-id.yaml
└── dynamodb-backup/        # Complete DynamoDB backup examples
    ├── complete-dynamodb-backup.yaml
    ├── dynamodb-pitr.yaml
    └── dynamodb-cross-region.yaml
```

## Quick Start

### 1. Set Up Prerequisites

Create an IAM role for AWS Backup:

```bash
# Create trust policy
cat > trust-policy.json << 'EOF'
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": "backup.amazonaws.com"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
EOF

# Create role and attach policies
aws iam create-role \
  --role-name AWSBackupDefaultServiceRole \
  --assume-role-policy-document file://trust-policy.json

aws iam attach-role-policy \
  --role-name AWSBackupDefaultServiceRole \
  --policy-arn arn:aws:iam::aws:policy/service-role/AWSBackupServiceRolePolicyForBackup

aws iam attach-role-policy \
  --role-name AWSBackupDefaultServiceRole \
  --policy-arn arn:aws:iam::aws:policy/service-role/AWSBackupServiceRolePolicyForRestores
```

### 2. Deploy Resources

```bash
# Create a backup vault
kubectl apply -f backup-vault/basic-vault.yaml

# Create a backup plan
kubectl apply -f backup-plan/daily-backup-plan.yaml

# Wait for the plan to be ready
kubectl wait --for=condition=ACK.ResourceSynced backupplan/daily-backup-plan --timeout=60s

# Create a backup selection
kubectl apply -f backup-selection/tag-based.yaml
```

### 3. Verify Deployment

```bash
# Check all resources
kubectl get backupvault,backupplan,backupselection

# View detailed status
kubectl describe backupvault basic-vault
kubectl describe backupplan daily-backup-plan
kubectl describe backupselection tag-based-selection
```

## Customization

Before applying these examples, update the following values:

1. **AWS Account ID**: Replace `123456789012` with your account ID
2. **Region**: Update region in ARNs (e.g., `us-west-2`)
3. **IAM Role ARN**: Update the backup service role ARN
4. **Resource ARNs**: Update with your actual resource ARNs

## Use Cases

### Daily Backups with 30-Day Retention
See `backup-plan/daily-backup-plan.yaml`

### Weekly Backups with Cold Storage
See `backup-plan/weekly-with-cold-storage.yaml`

### Cross-Region Disaster Recovery
See `backup-plan/cross-region-copy.yaml` and `dynamodb-backup/dynamodb-cross-region.yaml`

### Point-in-Time Recovery
See `backup-plan/continuous-backup.yaml` and `dynamodb-backup/dynamodb-pitr.yaml`

### DynamoDB Table Backups
See the `dynamodb-backup/` directory for complete examples

## Cleanup

```bash
# Delete in reverse order
kubectl delete backupselection --all
kubectl delete backupplan --all
kubectl delete backupvault --all
```

Note: BackupVaults with recovery points cannot be deleted. Remove recovery points first using the AWS Console or CLI.
