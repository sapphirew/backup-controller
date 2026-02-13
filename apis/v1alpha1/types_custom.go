// Copyright Amazon.com Inc. or its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License"). You may
// not use this file except in compliance with the License. A copy of the
// License is located at
//
//     http://aws.amazon.com/apache2.0/
//
// or in the "license" file accompanying this file. This file is distributed
// on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either
// express or implied. See the License for the specific language governing
// permissions and limitations under the License.

package v1alpha1

import (
	ackv1alpha1 "github.com/aws-controllers-k8s/runtime/apis/core/v1alpha1"
)

// BackupVaultLockConfiguration defines vault lock settings for compliance.
// Vault Lock helps enforce retention policies and prevent accidental or
// malicious deletion of backups.
type BackupVaultLockConfiguration struct {
	// The minimum retention period that the vault retains its recovery points.
	// If this parameter is specified, any backup or copy job to the vault must
	// have a lifecycle policy with a retention period equal to or longer than
	// the minimum retention period. If the job's retention period is shorter than
	// that minimum retention period, then the vault fails that backup or copy job,
	// and you should either modify your lifecycle settings or use a different vault.
	// +kubebuilder:validation:Minimum=1
	MinRetentionDays *int64 `json:"minRetentionDays,omitempty"`

	// The maximum retention period that the vault retains its recovery points.
	// If this parameter is specified, any backup or copy job to the vault must
	// have a lifecycle policy with a retention period equal to or shorter than
	// the maximum retention period. If the job's retention period is longer than
	// that maximum retention period, then the vault fails the backup or copy job,
	// and you should either modify your lifecycle settings or use a different vault.
	MaxRetentionDays *int64 `json:"maxRetentionDays,omitempty"`

	// The number of days before the lock date. During this time, the vault can
	// still be modified (governance mode). After the changeable period ends,
	// the vault lock becomes immutable and cannot be changed (compliance mode).
	// If not specified, the vault lock is immediately in compliance mode.
	// +kubebuilder:validation:Minimum=3
	ChangeableForDays *int64 `json:"changeableForDays,omitempty"`
}

// BackupVaultNotifications defines SNS notification settings for a backup vault.
// When specified, the controller will call PutBackupVaultNotifications API to
// configure notifications for backup vault events.
type BackupVaultNotifications struct {
	// The Amazon Resource Name (ARN) that specifies the topic for a backup vault's
	// events; for example, arn:aws:sns:us-west-2:111122223333:MyVaultTopic.
	// +kubebuilder:validation:Required
	SNSTopicARN *string `json:"snsTopicARN"`

	// An array of events that indicate the status of jobs to back up resources
	// to the backup vault. Valid values include:
	// - BACKUP_JOB_STARTED
	// - BACKUP_JOB_COMPLETED
	// - BACKUP_JOB_SUCCESSFUL
	// - BACKUP_JOB_FAILED
	// - BACKUP_JOB_EXPIRED
	// - RESTORE_JOB_STARTED
	// - RESTORE_JOB_COMPLETED
	// - RESTORE_JOB_SUCCESSFUL
	// - RESTORE_JOB_FAILED
	// - COPY_JOB_STARTED
	// - COPY_JOB_SUCCESSFUL
	// - COPY_JOB_FAILED
	// - RECOVERY_POINT_MODIFIED
	// - S3_BACKUP_OBJECT_FAILED
	// - S3_RESTORE_OBJECT_FAILED
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	BackupVaultEvents []*string `json:"backupVaultEvents"`
}

// TargetBackupVaultReference provides a way to reference a BackupVault resource
// for use in backup plan rules. This is a helper type for users who want to
// reference BackupVault resources by Kubernetes name rather than AWS vault name.
//
// Note: The ACK code generator doesn't natively support references within array
// elements (like Rules[].TargetBackupVaultName). Users have two options:
//
// Option 1: Use the vault name directly in the rule:
//
//	rules:
//	  - ruleName: "daily-backup"
//	    targetBackupVaultName: "my-vault-name"
//
// Option 2: Create the BackupVault CR first, then reference its spec.backupVaultName:
//
//	# First, create the BackupVault
//	apiVersion: backup.services.k8s.aws/v1alpha1
//	kind: BackupVault
//	metadata:
//	  name: my-backup-vault
//	spec:
//	  backupVaultName: "production-vault"
//
//	# Then, use the same vault name in the BackupPlan
//	apiVersion: backup.services.k8s.aws/v1alpha1
//	kind: BackupPlan
//	metadata:
//	  name: daily-backup-plan
//	spec:
//	  backupPlan:
//	    backupPlanName: "daily-backup"
//	    rules:
//	      - ruleName: "daily-rule"
//	        targetBackupVaultName: "production-vault"  # Same as BackupVault.spec.backupVaultName
//
// For cross-resource dependency management, users can use Kubernetes tools like
// Kustomize or Helm to ensure BackupVault resources are created before BackupPlan
// resources that reference them.
type TargetBackupVaultReference struct {
	// Reference to a BackupVault resource.
	// When specified, the controller would resolve this reference and populate
	// TargetBackupVaultName from the referenced BackupVault's spec.backupVaultName.
	//
	// Note: This field is provided for documentation purposes. The actual
	// reference resolution for array elements is not yet supported by the
	// ACK code generator. Users should use targetBackupVaultName directly.
	From *ackv1alpha1.AWSResourceReferenceWrapper `json:"from,omitempty"`
}
