package messagingChannels

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ForceCLI/force-md/internal"
)

const textChannel = `<?xml version="1.0" encoding="UTF-8"?>
<MessagingChannel xmlns="http://soap.sforce.com/2006/04/metadata">
    <automatedResponses>
        <autoResponseContentType>TextResponse</autoResponseContentType>
        <language>en_US</language>
        <response>Reply HELP for help &amp; STOP to opt out.</response>
        <type>HelpResponse</type>
    </automatedResponses>
    <channelUsages>
        <channelConsentType>ExplicitOptIn</channelConsentType>
        <deploymentType>DigitalEngagementConversation</deploymentType>
    </channelUsages>
    <embeddedConfig>
        <authMode>UnAuth</authMode>
        <isAttachmentUploadEnabled>true</isAttachmentUploadEnabled>
        <messagingAuthorizations>
            <authorizationType>JWT</authorizationType>
            <enabled>false</enabled>
        </messagingAuthorizations>
    </embeddedConfig>
    <isFeedbackEnabled>false</isFeedbackEnabled>
    <masterLabel>Support Line</masterLabel>
    <messagingChannelType>Text</messagingChannelType>
    <messagingKeywords>
        <keyword>stop</keyword>
        <keyword>quit</keyword>
        <keywordType>OptOut</keywordType>
        <language>en_US</language>
    </messagingKeywords>
    <platformKey>+15555550100</platformKey>
    <sessionHandlerQueue>Support_Queue</sessionHandlerQueue>
    <sessionHandlerType>Queue</sessionHandlerType>
</MessagingChannel>
`

func openChannel(t *testing.T) *MessagingChannel {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Support_Line.messagingChannel-meta.xml")
	if err := os.WriteFile(path, []byte(textChannel), 0644); err != nil {
		t.Fatal(err)
	}
	c, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return c
}

func TestOpenReadsChannel(t *testing.T) {
	c := openChannel(t)
	if got := string(c.Type()); got != "MessagingChannel" {
		t.Errorf("Type = %q", got)
	}
	if c.MasterLabel.String() != "Support Line" || c.MessagingChannelType.String() != "Text" || c.PlatformKey.String() != "+15555550100" {
		t.Errorf("channel = %+v", c)
	}
	if c.SessionHandlerType.String() != "Queue" || c.SessionHandlerQueue.String() != "Support_Queue" {
		t.Errorf("session handler = %+v %+v", c.SessionHandlerType, c.SessionHandlerQueue)
	}
	if len(c.ChannelUsages) != 1 || c.ChannelUsages[0].ChannelConsentType.String() != "ExplicitOptIn" {
		t.Errorf("channelUsages = %+v", c.ChannelUsages)
	}
	if len(c.MessagingKeywords) != 1 || len(c.MessagingKeywords[0].Keyword) != 2 || c.MessagingKeywords[0].Keyword[1].String() != "quit" {
		t.Errorf("keywords = %+v", c.MessagingKeywords)
	}
	if c.EmbeddedConfig == nil || c.EmbeddedConfig.AuthMode.String() != "UnAuth" || len(c.EmbeddedConfig.MessagingAuthorizations) != 1 {
		t.Errorf("embeddedConfig = %+v", c.EmbeddedConfig)
	}
	if got := c.AutomatedResponses[0].Response.String(); got != "Reply HELP for help & STOP to opt out." {
		t.Errorf("response = %q", got)
	}
}

func TestRoundTrip(t *testing.T) {
	out, err := internal.Marshal(openChannel(t))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(out) != textChannel {
		t.Errorf("round trip changed the channel:\n%s", out)
	}
}
