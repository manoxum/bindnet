package com.bindnet.node.core.vpn

import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.pairing.PairingClient
import com.bindnet.node.core.pairing.ProtocolJson
import com.bindnet.node.core.pairing.VpnGrant
import com.bindnet.node.core.pairing.VpnRequest
import com.bindnet.node.core.peer.PeerException
import java.io.IOException
import kotlinx.serialization.encodeToString

/** Permissão de VPN deste celular e países disponíveis. */
fun PairingClient.vpnGrant(pairing: Pairing): VpnGrant = vpnCall("GET", "/${pairing.id}/vpn/grant", null, pairing)

/** Pede a VPN ao dono ou, já permitida, muda o país ("" = automático). */
fun PairingClient.requestVpn(pairing: Pairing, country: String): VpnGrant =
    vpnCall("POST", "/${pairing.id}/vpn/request", ProtocolJson.encodeToString(VpnRequest(country)).toByteArray(), pairing)

private fun PairingClient.vpnCall(method: String, suffix: String, body: ByteArray?, pairing: Pairing): VpnGrant = try {
    decode(signedCall(method, suffix, body, pairing))
} catch (error: PeerException) {
    throw if (error.status == 404 || error.status == 405) IOException(VpnHandshake.OLD_SERVER) else error
}
