package com.bindnet.node.core.portal

import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.pairing.PairingClient
import com.bindnet.node.core.pairing.ProtocolJson
import kotlinx.serialization.encodeToString

fun PairingClient.portal(pairing: Pairing): PortalView = decode(signedCall("GET", "/${pairing.id}/portal", null, pairing))

fun PairingClient.redeemVoucher(pairing: Pairing, code: String): PortalView =
    decode(signedCall("POST", "/${pairing.id}/portal/redeem", ProtocolJson.encodeToString(VoucherRequest(code)).toByteArray(), pairing))

fun PairingClient.markRead(pairing: Pairing, message: String): PortalView =
    decode(signedCall("POST", "/${pairing.id}/portal/read", ProtocolJson.encodeToString(ReadRequest(message)).toByteArray(), pairing))
