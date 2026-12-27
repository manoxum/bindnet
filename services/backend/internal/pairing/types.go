package pairing

import (
	"bindnet/backend/internal/pairing/actions"
	"bindnet/backend/internal/pairing/meshssh/gateway"
	"bindnet/backend/internal/pairing/meshssh/records"
	"bindnet/backend/internal/pairing/mobile"
	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/node"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/signing"
)

type (
	Pairing      = model.Pairing
	Public       = model.Public
	Terms        = model.Terms
	ResolvedName = model.ResolvedName
	Catalog      = model.Catalog
	Found        = model.Found
	Locator      = model.Locator
)

type (
	Identity      = protocol.Identity
	HostInfo      = netaddr.HostInfo
	HostLookup    = netaddr.HostLookup
	Notifier      = node.Notifier
	Invite        = mobile.Invite
	LeafSigner    = mobile.LeafSigner
	ChannelStatus = actions.ChannelStatus
	SSHPeer       = records.SSHPeer
	SSHRequest    = records.SSHRequest
	HostUser      = gateway.HostUser
)

const (
	StatePendingOut      = model.StatePendingOut
	StatePendingIn       = model.StatePendingIn
	StateActive          = model.StateActive
	StateDeclinedLocal   = model.StateDeclinedLocal
	StateDeclinedRemote  = model.StateDeclinedRemote
	StateCancelledLocal  = model.StateCancelledLocal
	StateCancelledRemote = model.StateCancelledRemote
	StateRevokedLocal    = model.StateRevokedLocal
	StateRevokedRemote   = model.StateRevokedRemote
	RoleIssuer           = model.RoleIssuer
	RoleReceiver         = model.RoleReceiver
	NameLocal            = model.NameLocal
	NameExposed          = model.NameExposed
	NameMesh             = model.NameMesh
)

const (
	HeaderPairingID = signing.HeaderPairingID
	HeaderTimestamp = signing.HeaderTimestamp
	HeaderSignature = signing.HeaderSignature
	HeaderToken     = signing.HeaderToken
)

const (
	DirectDomain = netaddr.DirectDomain
	PhonePort    = mobile.PhonePort
)

var (
	ErrNotFound = model.ErrNotFound
	ErrConflict = model.ErrConflict
	ErrNotLive  = model.ErrNotLive
	ErrMeshOff  = model.ErrMeshOff
)
