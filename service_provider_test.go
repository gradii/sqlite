package sqlite

import (
	"testing"

	"github.com/gradii/framework/contracts/binding"
	"github.com/gradii/framework/contracts/foundation"
	"github.com/gradii/framework/errors"
	mocksconfig "github.com/gradii/framework/mocks/config"
	mocksfoundation "github.com/gradii/framework/mocks/foundation"
	mockslog "github.com/gradii/framework/mocks/log"
	sqliteerrors "github.com/gradii/sqlite/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestServiceProviderRelationship(t *testing.T) {
	provider := &ServiceProvider{}
	relationship := provider.Relationship()

	assert.Equal(t, []string{Binding}, relationship.Bindings)
	assert.Equal(t, []string{binding.Config, binding.Log}, relationship.Dependencies)
	assert.Equal(t, []string{binding.DB, binding.Orm, binding.Schema}, relationship.ProvideFor)
}

func TestServiceProviderRegister(t *testing.T) {
	originApp := App
	t.Cleanup(func() {
		App = originApp
	})

	mockApp := mocksfoundation.NewApplication(t)
	var callback func(foundation.Application, map[string]any) (any, error)
	mockApp.EXPECT().BindWith(Binding, mock.Anything).Run(func(_ any, fn func(foundation.Application, map[string]any) (any, error)) {
		callback = fn
	}).Once()

	provider := &ServiceProvider{}
	provider.Register(mockApp)
	provider.Boot(mockApp)
	require.NotNil(t, callback)
	assert.Same(t, mockApp, App)

	t.Run("missing config facade", func(t *testing.T) {
		app := mocksfoundation.NewApplication(t)
		app.EXPECT().MakeConfig().Return(nil).Once()

		instance, err := callback(app, map[string]any{"connection": "sqlite"})
		assert.Nil(t, instance)
		assert.EqualError(t, err, errors.ConfigFacadeNotSet.SetModule(Name).Error())
	})

	t.Run("missing log facade", func(t *testing.T) {
		app := mocksfoundation.NewApplication(t)
		app.EXPECT().MakeConfig().Return(mocksconfig.NewConfig(t)).Once()
		app.EXPECT().MakeLog().Return(nil).Once()

		instance, err := callback(app, map[string]any{"connection": "sqlite"})
		assert.Nil(t, instance)
		assert.EqualError(t, err, errors.LogFacadeNotSet.SetModule(Name).Error())
	})

	for _, tc := range []struct {
		name       string
		parameters map[string]any
	}{
		{name: "nil parameters", parameters: nil},
		{name: "missing connection key", parameters: map[string]any{}},
		{name: "empty connection name", parameters: map[string]any{"connection": ""}},
		{name: "non-string connection parameter", parameters: map[string]any{"connection": 123}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := mocksfoundation.NewApplication(t)
			app.EXPECT().MakeConfig().Return(mocksconfig.NewConfig(t)).Once()
			app.EXPECT().MakeLog().Return(mockslog.NewLog(t)).Once()

			var instance any
			var err error
			require.NotPanics(t, func() {
				instance, err = callback(app, tc.parameters)
			})
			assert.Nil(t, instance)
			assert.ErrorIs(t, err, sqliteerrors.ConnectionNotSet)
		})
	}

	t.Run("valid connection resolves driver", func(t *testing.T) {
		app := mocksfoundation.NewApplication(t)
		app.EXPECT().MakeConfig().Return(mocksconfig.NewConfig(t)).Once()
		app.EXPECT().MakeLog().Return(mockslog.NewLog(t)).Once()

		instance, err := callback(app, map[string]any{"connection": "sqlite"})
		require.NoError(t, err)
		driverInstance, ok := instance.(*Sqlite)
		require.True(t, ok)
		assert.Equal(t, "sqlite", driverInstance.config.Connection())
	})
}
