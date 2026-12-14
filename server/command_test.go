// Copyright (c) 2017-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
)

const restrictedMeetingText = "Creating Zoom meeting is disabled for this channel."

func newCommandTestPlugin(t *testing.T, restrictMeetingCreation bool) (*Plugin, *plugintest.API) {
	t.Helper()

	api := &plugintest.API{}
	api.On("GetUser", "user-id").Return(&model.User{Id: "user-id"}, nil)
	api.On("GetChannel", "channel-id").Return(&model.Channel{Id: "channel-id", Type: model.ChannelTypeOpen}, nil)
	api.On("KVGet", zoomChannelSettings).Return([]byte{}, nil)

	p := &Plugin{}
	p.SetAPI(api)
	p.setConfiguration(&configuration{RestrictMeetingCreation: restrictMeetingCreation})

	return p, api
}

func TestExecuteCommandStartsMeetingWithoutAction(t *testing.T) {
	for name, command := range map[string]string{
		"bare /zoom":        "/zoom",
		"/zoom start":       "/zoom start",
		"/zoom start topic": "/zoom start Sprint planning",
	} {
		t.Run(name, func(t *testing.T) {
			p, api := newCommandTestPlugin(t, true)

			msg, err := p.executeCommand(nil, &model.CommandArgs{
				Command:   command,
				UserId:    "user-id",
				ChannelId: "channel-id",
			})

			require.NoError(t, err)
			assert.Equal(t, restrictedMeetingText, msg)
			api.AssertCalled(t, "GetChannel", "channel-id")
		})
	}
}

func TestExecuteCommandHelpDoesNotStartMeeting(t *testing.T) {
	p, api := newCommandTestPlugin(t, true)
	api.On("HasPermissionTo", "user-id", model.PermissionManageSystem).Return(false)

	msg, err := p.executeCommand(nil, &model.CommandArgs{
		Command:   "/zoom help",
		UserId:    "user-id",
		ChannelId: "channel-id",
	})

	require.NoError(t, err)
	assert.Contains(t, msg, "Slash Command Help")
	assert.Contains(t, msg, "`/zoom`")
	api.AssertNotCalled(t, "GetChannel", "channel-id")
}
