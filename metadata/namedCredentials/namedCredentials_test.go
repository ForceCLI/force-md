package namedCredentials

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/ForceCLI/force-md/general"
	"github.com/ForceCLI/force-md/internal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNamedCredentialOpenSupportsLegacyRootFields(t *testing.T) {
	tmpDir := t.TempDir()
	metaPath := filepath.Join(tmpDir, "LegacyDadJokes.namedCredential-meta.xml")
	metaContent := `<?xml version="1.0" encoding="UTF-8"?>
<NamedCredential xmlns="http://soap.sforce.com/2006/04/metadata">
    <allowMergeFieldsInBody>false</allowMergeFieldsInBody>
    <allowMergeFieldsInHeader>false</allowMergeFieldsInHeader>
    <calloutStatus>Enabled</calloutStatus>
    <endpoint>https://icanhazdadjoke.com/</endpoint>
    <generateAuthorizationHeader>false</generateAuthorizationHeader>
    <label>Legacy Dad Jokes</label>
    <principalType>Anonymous</principalType>
    <protocol>NoAuthentication</protocol>
</NamedCredential>`

	require.NoError(t, os.WriteFile(metaPath, []byte(metaContent), 0o644))

	namedCredential, err := Open(metaPath)
	require.NoError(t, err)
	require.NotNil(t, namedCredential)

	assert.Equal(t, "LegacyDadJokes", string(namedCredential.GetMetadataInfo().Name()))
	assert.Equal(t, "Legacy Dad Jokes", namedCredential.Label.String())
	require.NotNil(t, namedCredential.Endpoint)
	require.NotNil(t, namedCredential.PrincipalType)
	require.NotNil(t, namedCredential.Protocol)
	assert.Equal(t, "https://icanhazdadjoke.com/", namedCredential.Endpoint.String())
	assert.Equal(t, "Anonymous", namedCredential.PrincipalType.String())
	assert.Equal(t, "NoAuthentication", namedCredential.Protocol.String())
	assert.Equal(t, "Enabled", namedCredential.CalloutStatus.String())
	assert.False(t, namedCredential.GenerateAuthorizationHeader.ToBool())
	assert.Empty(t, namedCredential.NamedCredentialParameters)
	assert.Nil(t, namedCredential.AuthProvider)
}

func TestNamedCredentialMarshalOmitsUnsetLegacyRootFields(t *testing.T) {
	namedCredential := &NamedCredential{}
	namedCredential.Xmlns = "http://soap.sforce.com/2006/04/metadata"
	namedCredential.Label = NewTextLiteral("Modern Credential")
	namedCredential.NamedCredentialType = NewTextLiteral("SecuredEndpoint")
	namedCredential.GenerateAuthorizationHeader = &BooleanText{Text: "true"}
	namedCredential.NamedCredentialParameters = []NamedCredentialParameter{
		{
			ParameterName:  NewTextLiteral("Url"),
			ParameterType:  NewTextLiteral("Url"),
			ParameterValue: NewTextLiteral("https://api.example.com"),
		},
	}

	marshaled, err := internal.Marshal(namedCredential)
	require.NoError(t, err)

	assert.NotContains(t, string(marshaled), "<endpoint>")
	assert.NotContains(t, string(marshaled), "<principalType>")
	assert.NotContains(t, string(marshaled), "<protocol>")
	assert.NotContains(t, string(marshaled), "<authProvider>")
}

func roundTrip(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Probe.namedCredential")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	namedCredential, err := Open(path)
	require.NoError(t, err)
	written, err := internal.Marshal(namedCredential)
	require.NoError(t, err)
	assert.Equal(t, content, string(written))
}

// A credential an org retrieved is written back as the org wrote it, without
// the elements the file leaves out.
func TestNamedCredentialRoundTripKeepsARetrievedCredential(t *testing.T) {
	roundTrip(t, `<?xml version="1.0" encoding="UTF-8"?>
<NamedCredential xmlns="http://soap.sforce.com/2006/04/metadata">
    <allowMergeFieldsInBody>false</allowMergeFieldsInBody>
    <allowMergeFieldsInHeader>false</allowMergeFieldsInHeader>
    <calloutStatus>Enabled</calloutStatus>
    <generateAuthorizationHeader>true</generateAuthorizationHeader>
    <label>Retrieve Named</label>
    <namedCredentialParameters>
        <parameterName>Url</parameterName>
        <parameterType>Url</parameterType>
        <parameterValue>https://named.example.com</parameterValue>
    </namedCredentialParameters>
    <namedCredentialParameters>
        <externalCredential>Retrieve_External</externalCredential>
        <parameterName>ExternalCredential</parameterName>
        <parameterType>Authentication</parameterType>
    </namedCredentialParameters>
    <namedCredentialType>SecuredEndpoint</namedCredentialType>
</NamedCredential>
`)
}

func TestNamedCredentialRoundTripKeepsEveryElement(t *testing.T) {
	roundTrip(t, `<?xml version="1.0" encoding="UTF-8"?>
<NamedCredential xmlns="http://soap.sforce.com/2006/04/metadata">
    <allowMergeFieldsInBody>true</allowMergeFieldsInBody>
    <allowMergeFieldsInHeader>false</allowMergeFieldsInHeader>
    <authProvider>Probe_Provider</authProvider>
    <authTokenEndpointUrl>https://login.example.com/token</authTokenEndpointUrl>
    <awsAccessKey>AKIAPROBE</awsAccessKey>
    <awsAccessSecret>aws-secret</awsAccessSecret>
    <awsRegion>us-east-1</awsRegion>
    <awsService>s3</awsService>
    <calloutStatus>Enabled</calloutStatus>
    <certificate>Probe_Certificate</certificate>
    <description>Partners &amp; customers</description>
    <endpoint>https://legacy.example.com</endpoint>
    <generateAuthorizationHeader>true</generateAuthorizationHeader>
    <jwtAudience>https://audience.example.com</jwtAudience>
    <jwtFormulaSubject>$User.Email</jwtFormulaSubject>
    <jwtIssuer>probe-issuer</jwtIssuer>
    <jwtSigningCertificate>Probe_Signing</jwtSigningCertificate>
    <jwtTextSubject>probe-subject</jwtTextSubject>
    <jwtValidityPeriodSeconds>300</jwtValidityPeriodSeconds>
    <label>Probe Credential</label>
    <namedCredentialParameters>
        <certificate>Param_Certificate</certificate>
        <description>The URL</description>
        <externalCredential>Probe_External</externalCredential>
        <globalNamedPrincipalCredential>true</globalNamedPrincipalCredential>
        <managedFeatureEnabledCallout>false</managedFeatureEnabledCallout>
        <outboundNetworkConnection>Probe_Connection</outboundNetworkConnection>
        <parameterName>Url</parameterName>
        <parameterType>Url</parameterType>
        <parameterValue>https://named.example.com</parameterValue>
        <readOnlyNamedCredential>false</readOnlyNamedCredential>
        <sequenceNumber>1</sequenceNumber>
        <systemUserNamedCredential>true</systemUserNamedCredential>
    </namedCredentialParameters>
    <namedCredentialType>Legacy</namedCredentialType>
    <oauthRefreshToken>refresh-token</oauthRefreshToken>
    <oauthScope>api refresh_token</oauthScope>
    <oauthToken>access-token</oauthToken>
    <outboundNetworkConnection>Probe_Connection</outboundNetworkConnection>
    <password>s3cret</password>
    <principalType>NamedUser</principalType>
    <protocol>Password</protocol>
    <username>probe-user</username>
</NamedCredential>
`)
}
