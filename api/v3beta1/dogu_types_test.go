package v3beta1

import (
	"testing"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var testDogu = &Dogu{
	TypeMeta: metav1.TypeMeta{
		APIVersion: "k8s.cloudogu.com/v3beta1",
		Kind:       "Dogu",
	},
	ObjectMeta: metav1.ObjectMeta{
		Name:      "dogu",
		Namespace: "ecosystem",
	},
	Spec: DoguSpec{
		Name:          "dogu",
		DoguNamespace: "namespace",
		Version:       "1.2.3",
		UpgradeConfig: UpgradeConfig{},
	},
	Status: DoguStatus{},
}

func TestDogu_GetObjectMeta(t *testing.T) {
	actual := testDogu.GetObjectMeta()

	expectedObjKey := &metav1.ObjectMeta{
		Namespace: "ecosystem",
		Name:      "dogu",
	}
	assert.Equal(t, expectedObjKey, actual)
}

func TestDogu_GetSimpleNameVersion(t *testing.T) {
	t.Run("should get simple name version", func(t *testing.T) {
		sut := &Dogu{ObjectMeta: metav1.ObjectMeta{Name: "dogu"}, Spec: DoguSpec{Name: "dogu", Version: "1.2.3"}}
		version, err := sut.GetSimpleNameVersion()
		assert.NoError(t, err)
		assert.Equal(t, "dogu", version.Name.String())
		assert.Equal(t, "1.2.3", version.Version.String())
	})

	t.Run("should fail to parse version", func(t *testing.T) {
		sut := &Dogu{ObjectMeta: metav1.ObjectMeta{Name: "dogu"}, Spec: DoguSpec{Name: "dogu", Version: "1.2xxx"}}
		_, err := sut.GetSimpleNameVersion()
		assert.Error(t, err)
	})

}

func TestDogu_GetConditions(t *testing.T) {
	dogu := Dogu{
		Status: DoguStatus{
			Conditions: []metav1.Condition{
				{Type: "aType"},
			},
		},
	}

	conditions := dogu.GetConditions()

	assert.Equal(t, "aType", conditions[0].Type)
}

func TestDogu_SetConditions(t *testing.T) {
	dogu := Dogu{}

	dogu.SetConditions([]metav1.Condition{
		{Type: "aType"},
	})

	assert.Equal(t, "aType", dogu.Status.Conditions[0].Type)

}

func TestIsOperationInProgress(t *testing.T) {
	tests := []struct {
		reason string
		want   bool
	}{
		{ReasonInstalling, true},
		{ReasonUpgrading, true},
		{ReasonResizingPVC, true},
		{ReasonChangingExportMode, true},
		{ReasonStarting, true},
		{ReasonStopping, true},
		{ReasonDeleting, true},
		{ReasonMigrationPending, true},
		{ReasonSucceeded, false},
		{ReasonInstallFailed, false},
		{ReasonUpgradeFailed, false},
		{ReasonDeletionFailed, false},
		{ReasonDeletionStalled, false},
		{ReasonMigrationFailed, false},
		{ReasonStopped, false},
		{ReasonWorkloadsNotReady, false},
		{"", false},
		{"unknown", false},
	}
	for _, tt := range tests {
		t.Run(tt.reason, func(t *testing.T) {
			assert.Equal(t, tt.want, IsOperationInProgress(tt.reason))
		})
	}
}

func TestDogu_IsV3(t *testing.T) {
	t.Run("should return true for V3 dogu", func(t *testing.T) {
		dogu := newDogu("dogu", "testing", DoguApiVersionV3)
		assert.True(t, dogu.IsV3())
	})
	t.Run("should return false for V2 dogu", func(t *testing.T) {
		dogu := newDogu("dogu", "testing", DoguApiVersionV2)
		assert.False(t, dogu.IsV3())
	})
}

func TestDogu_GetQualifiedName(t *testing.T) {
	t.Run("should return qualified name for regular dogu", func(t *testing.T) {
		dogu := newDogu("dogu", "testing", DoguApiVersionV3)
		expectedName, _ := cescommons.NewQualifiedName("testing", "dogu")
		qualifiedName, err := dogu.GetQualifiedName()
		assert.NoError(t, err)
		assert.Equal(t, expectedName, qualifiedName)
	})
	t.Run("should return error for dogu without namespace", func(t *testing.T) {
		dogu := newDogu("dogu", "", DoguApiVersionV3)
		_, err := dogu.GetQualifiedName()
		assert.Error(t, err)
	})
	t.Run("should return error for dogu without name", func(t *testing.T) {
		dogu := newDogu("", "namespace", DoguApiVersionV3)
		_, err := dogu.GetQualifiedName()
		assert.Error(t, err)
	})
}

func TestDoguStatus_GetHealthStatus(t *testing.T) {
	t.Run("should return unavailable without Healthy Condition", func(t *testing.T) {
		dogu := newDogu("dogu", "testing", DoguApiVersionV3)
		health := dogu.Status.GetHealthStatus()
		assert.Equal(t, UnavailableHealthStatus, health)
	})
	t.Run("should return unknown with Healthy Condition Unknown", func(t *testing.T) {
		dogu := newDogu("dogu", "testing", DoguApiVersionV3)
		addHealthyCondition(&dogu, metav1.ConditionUnknown)
		health := dogu.Status.GetHealthStatus()
		assert.Equal(t, UnknownHealthStatus, health)
	})
	t.Run("should return unavailable with Healthy Condition False", func(t *testing.T) {
		dogu := newDogu("dogu", "testing", DoguApiVersionV3)
		addHealthyCondition(&dogu, metav1.ConditionFalse)
		health := dogu.Status.GetHealthStatus()
		assert.Equal(t, UnavailableHealthStatus, health)
	})
	t.Run("should return available with Healthy Condition True", func(t *testing.T) {
		dogu := newDogu("dogu", "testing", DoguApiVersionV3)
		addHealthyCondition(&dogu, metav1.ConditionTrue)
		health := dogu.Status.GetHealthStatus()
		assert.Equal(t, AvailableHealthStatus, health)
	})
}

func newDogu(name, namespace string, apiVersion DoguApiVersion) Dogu {
	return Dogu{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
		},
		Spec: DoguSpec{
			Name:           name,
			DoguNamespace:  namespace,
			DoguApiVersion: apiVersion,
		},
	}
}

func addHealthyCondition(dogu *Dogu, status metav1.ConditionStatus) {
	dogu.Status.Conditions = append(dogu.Status.Conditions, metav1.Condition{
		Type:   ConditionHealthy,
		Reason: "Whatever",
		Status: status,
	})
}
