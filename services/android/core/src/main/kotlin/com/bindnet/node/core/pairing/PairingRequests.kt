package com.bindnet.node.core.pairing

import com.bindnet.node.core.Channel
import java.io.IOException
import java.util.UUID
import kotlinx.serialization.encodeToString

/** Pede o emparelhamento pelo primeiro canal que responda pelo Bindnet esperado. */
fun PairingClient.request(addresses: List<String>, expectedFingerprint: String?, device: DeviceIdentity): Pairing {
    val keys = PairingCrypto.newKeyPair()
    val id = UUID.randomUUID().toString()
    val message = PairingRequest(id, device.fingerprint, device.name.take(100), publicKey = keys.publicHex, ca = device.caPem)
    val body = ProtocolJson.encodeToString(message).toByteArray()
    val peer = firstChannel(addresses) { channel ->
        val identity = identity(channel)
        if (expectedFingerprint != null && identity.fingerprint != expectedFingerprint) {
            throw IOException("respondeu outro Bindnet (${identity.nodeName})")
        }
        http.call(channel, "POST", "/inbox", body)
        identity
    }
    return Pairing(
        id = id, privateKey = keys.privateHex, publicKey = keys.publicHex,
        peerFingerprint = peer.fingerprint, peerName = peer.nodeName,
        channels = addresses.filterNot(Channel::isGateway),
        gateway = addresses.firstOrNull(Channel::isGateway).orEmpty(), issuer = true,
    )
}

/** Aceita o pedido do computador; assinar prova-lhe que a chave é deste celular. */
fun PairingClient.accept(request: ComputerRequest, device: DeviceIdentity): Pairing {
    val keys = PairingCrypto.newKeyPair()
    val pairing = undecided(request).copy(privateKey = keys.privateHex, publicKey = keys.publicHex).accepted(
        AcceptMessage(
            request.fingerprint, request.nodeName, request.gateway, request.channels, request.publicKey, request.ca,
            request.offerEnabled, request.offerServices, request.expiresAt,
        ),
    )
    val message = PhoneAccept(device.fingerprint, device.name.take(100), keys.publicHex, device.caPem)
    val body = ProtocolJson.encodeToString(message).toByteArray()
    firstChannel(pairing.route) { http.call(it, "POST", "/${pairing.id}/accept", body, pairing) }
    return pairing
}

fun PairingClient.decline(request: ComputerRequest) {
    firstChannel(undecided(request).route) { http.call(it, "POST", "/${request.id}/decline", ByteArray(0)) }
}

private fun PairingClient.undecided(request: ComputerRequest) = Pairing(
    id = request.id, privateKey = "", publicKey = "", peerFingerprint = request.fingerprint, peerName = request.nodeName,
    channels = request.channels.mapNotNull(Channel::normalize).filterNot(Channel::isGateway),
    gateway = Channel.normalize(request.gateway).orEmpty(), issuer = false,
)
