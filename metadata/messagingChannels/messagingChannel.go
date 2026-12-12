package messagingChannels

import (
	"encoding/xml"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/ForceCLI/force-md/metadata"
)

const NAME = "MessagingChannel"

func init() {
	internal.TypeRegistry.Register(NAME, func(path string) (metadata.RegisterableMetadata, error) { return Open(path) })
}

// MessagingChannel is a Messaging channel, such as Embedded Messaging, SMS
// or WhatsApp, through which an org exchanges messages with messaging end
// users. Its file name is the channel's developer name.
type MessagingChannel struct {
	metadata.MetadataInfo
	XMLName                              xml.Name                            `xml:"MessagingChannel"`
	Xmlns                                string                              `xml:"xmlns,attr"`
	AutomatedResponses                   []MessagingAutoResponse             `xml:"automatedResponses"`
	ChannelUsages                        []MessagingChannelUsage             `xml:"channelUsages"`
	CountryCode                          *TextLiteral                        `xml:"countryCode"`
	CustomParameters                     []MessagingChannelCustomParameter   `xml:"customParameters"`
	Description                          *TextLiteral                        `xml:"description"`
	EmbeddedConfig                       *EmbeddedMessagingChannel           `xml:"embeddedConfig"`
	EndInactiveSessionTimeOut            *IntegerText                        `xml:"endInactiveSessionTimeOut"`
	EndUserIdleAction                    *TextLiteral                        `xml:"endUserIdleAction"`
	EndUserIdleTimeOut                   *IntegerText                        `xml:"endUserIdleTimeOut"`
	ExternalAccountId                    *TextLiteral                        `xml:"externalAccountId"`
	IsAgentMessageResetInactivityEnabled *BooleanText                        `xml:"isAgentMessageResetInactivityEnabled"`
	IsEndUserDataCaptured                *BooleanText                        `xml:"isEndUserDataCaptured"`
	IsEstimatedWaitTimeEnabled           *BooleanText                        `xml:"isEstimatedWaitTimeEnabled"`
	IsFeedbackEnabled                    *BooleanText                        `xml:"isFeedbackEnabled"`
	IsQueuePositionEnabled               *BooleanText                        `xml:"isQueuePositionEnabled"`
	IsSynchronousChatEnabled             *BooleanText                        `xml:"isSynchronousChatEnabled"`
	IsVoiceModeEnabled                   *BooleanText                        `xml:"isVoiceModeEnabled"`
	IsVoiceRecordingEnabled              *BooleanText                        `xml:"isVoiceRecordingEnabled"`
	MasterLabel                          *TextLiteral                        `xml:"masterLabel"`
	MessagingChannelType                 *TextLiteral                        `xml:"messagingChannelType"`
	MessagingKeywords                    []MessagingKeyword                  `xml:"messagingKeywords"`
	PlatformKey                          *TextLiteral                        `xml:"platformKey"`
	QueueRoutingConfig                   *TextLiteral                        `xml:"queueRoutingConfig"`
	SessionHandlerAsa                    *TextLiteral                        `xml:"sessionHandlerAsa"`
	SessionHandlerFlow                   *TextLiteral                        `xml:"sessionHandlerFlow"`
	SessionHandlerQueue                  *TextLiteral                        `xml:"sessionHandlerQueue"`
	SessionHandlerType                   *TextLiteral                        `xml:"sessionHandlerType"`
	SessionHandlerUser                   *TextLiteral                        `xml:"sessionHandlerUser"`
	StandardParameters                   []MessagingChannelStandardParameter `xml:"standardParameters"`
}

type MessagingAutoResponse struct {
	AutoResponseContentType *TextLiteral `xml:"autoResponseContentType"`
	Language                *TextLiteral `xml:"language"`
	MessageDefinitionName   *TextLiteral `xml:"messageDefinitionName"`
	Response                *TextLiteral `xml:"response"`
	ResponseTimeoutInMins   *IntegerText `xml:"responseTimeoutInMins"`
	Type                    *TextLiteral `xml:"type"`
}

type MessagingChannelUsage struct {
	ChannelConsentType *TextLiteral `xml:"channelConsentType"`
	DeploymentType     *TextLiteral `xml:"deploymentType"`
}

type MessagingChannelActionParameterMapping struct {
	ActionParameterName *TextLiteral `xml:"actionParameterName"`
}

type MessagingChannelCustomParameter struct {
	ActionParameterMappings []MessagingChannelActionParameterMapping `xml:"actionParameterMappings"`
	ExternalParameterName   *TextLiteral                             `xml:"externalParameterName"`
	MasterLabel             *TextLiteral                             `xml:"masterLabel"`
	MaxLength               *IntegerText                             `xml:"maxLength"`
	Name                    *TextLiteral                             `xml:"name"`
	ParameterDataType       *TextLiteral                             `xml:"parameterDataType"`
}

type MessagingChannelStandardParameter struct {
	ActionParameterMappings []MessagingChannelActionParameterMapping `xml:"actionParameterMappings"`
	ParameterType           *TextLiteral                             `xml:"parameterType"`
}

type EmbeddedMessagingChannel struct {
	AllowedFileTypes                *TextLiteral             `xml:"allowedFileTypes"`
	AnonymousUserJwtExpirationTime  *IntegerText             `xml:"anonymousUserJwtExpirationTime"`
	AuthMode                        *TextLiteral             `xml:"authMode"`
	ChatAbandonmentTimeout          *IntegerText             `xml:"chatAbandonmentTimeout"`
	ConnectedApp                    *TextLiteral             `xml:"connectedApp"`
	IsAbandonedChatsEnabled         *BooleanText             `xml:"isAbandonedChatsEnabled"`
	IsAgentAvlCheckEnabled          *BooleanText             `xml:"isAgentAvlCheckEnabled"`
	IsAttachmentUploadEnabled       *BooleanText             `xml:"isAttachmentUploadEnabled"`
	IsEstimatedWaitTimeEnabled      *BooleanText             `xml:"isEstimatedWaitTimeEnabled"`
	IsFallbackMessageEnabled        *BooleanText             `xml:"isFallbackMessageEnabled"`
	IsFileAttachmentExtUnrestricted *BooleanText             `xml:"isFileAttachmentExtUnrestricted"`
	IsFileTransferRepInitiated      *BooleanText             `xml:"isFileTransferRepInitiated"`
	IsSaveTranscriptEnabled         *BooleanText             `xml:"isSaveTranscriptEnabled"`
	MaxFileSize                     *IntegerText             `xml:"maxFileSize"`
	MessagingAuthorizations         []MessagingAuthorization `xml:"messagingAuthorizations"`
	OfflineFormFlow                 *TextLiteral             `xml:"offlineFormFlow"`
	QueueLimitType                  *TextLiteral             `xml:"queueLimitType"`
	QueueThreshold                  *IntegerText             `xml:"queueThreshold"`
	VerifiedUserJwtExpirationTime   *IntegerText             `xml:"verifiedUserJwtExpirationTime"`
}

type MessagingAuthorization struct {
	AuthIdentifier              *TextLiteral `xml:"authIdentifier"`
	AuthProviderName            *TextLiteral `xml:"authProviderName"`
	AuthorizationType           *TextLiteral `xml:"authorizationType"`
	Enabled                     *BooleanText `xml:"enabled"`
	PublicKeyCertificateSetName *TextLiteral `xml:"publicKeyCertificateSetName"`
}

type MessagingKeyword struct {
	Keyword     []TextLiteral `xml:"keyword"`
	KeywordType *TextLiteral  `xml:"keywordType"`
	Language    *TextLiteral  `xml:"language"`
}

func (c *MessagingChannel) SetMetadata(m metadata.MetadataInfo) {
	c.MetadataInfo = m
}

func (c *MessagingChannel) Type() metadata.MetadataType {
	return NAME
}

func Open(path string) (*MessagingChannel, error) {
	c := &MessagingChannel{}
	return c, metadata.ParseMetadataXml(c, path)
}
