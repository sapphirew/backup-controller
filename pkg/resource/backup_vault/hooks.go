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

package backup_vault

import (
	"context"

	svcapitypes "github.com/aws-controllers-k8s/backup-controller/apis/v1alpha1"
	ackcompare "github.com/aws-controllers-k8s/runtime/pkg/compare"
	ackrtlog "github.com/aws-controllers-k8s/runtime/pkg/runtime/log"
	svcsdk "github.com/aws/aws-sdk-go-v2/service/backup"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// customUpdateBackupVault handles the update of a BackupVault resource.
// BackupVault itself doesn't have an update API for the core fields.
// Lock configuration and notification configuration would require separate
// API calls (PutBackupVaultLockConfiguration and PutBackupVaultNotifications)
// which are not yet implemented as custom fields.
func (rm *resourceManager) customUpdateBackupVault(
	ctx context.Context,
	desired *resource,
	latest *resource,
	delta *ackcompare.Delta,
) (*resource, error) {
	var err error
	rlog := ackrtlog.FromContext(ctx)
	exit := rlog.Trace("rm.customUpdateBackupVault")
	defer func() {
		exit(err)
	}()

	ko := desired.ko.DeepCopy()

	// BackupVault core fields (name, encryption key) are immutable.
	// Tags are handled separately by the ACK runtime.
	// Lock configuration and notifications would require custom field support.

	// Re-read the resource to get the latest state
	readRes, err := rm.sdkFind(ctx, &resource{ko})
	if err != nil {
		return nil, err
	}

	return readRes, nil
}

// syncLockConfigurationStatus syncs the lock configuration status fields
// from the DescribeBackupVault response.
func syncLockConfigurationStatus(
	ko *svcapitypes.BackupVault,
	resp *svcsdk.DescribeBackupVaultOutput,
) {
	if resp.Locked != nil {
		ko.Status.Locked = resp.Locked
	}
	if resp.LockDate != nil {
		ko.Status.LockDate = &metav1.Time{Time: *resp.LockDate}
	}
	if resp.MinRetentionDays != nil {
		ko.Status.MinRetentionDays = resp.MinRetentionDays
	}
	if resp.MaxRetentionDays != nil {
		ko.Status.MaxRetentionDays = resp.MaxRetentionDays
	}
}
