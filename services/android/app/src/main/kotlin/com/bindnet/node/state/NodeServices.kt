package com.bindnet.node.state

import com.bindnet.node.core.certificates.Certificates
import com.bindnet.node.core.certificates.certificate
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.portal.PortalView
import com.bindnet.node.core.portal.markRead
import com.bindnet.node.core.portal.portal
import com.bindnet.node.core.portal.redeemVoucher
import com.bindnet.node.core.vpn.requestVpn
import com.bindnet.node.core.vpn.vpnGrant
import com.bindnet.node.model.checkChannels
import com.bindnet.node.model.markRead
import com.bindnet.node.model.refreshPortal
import com.bindnet.node.model.requestVpn
import java.security.PublicKey
import java.security.cert.X509Certificate
import kotlinx.coroutines.flow.update

/** Certificado (e a AC) com que este celular mostra um serviço ao browser. */
fun NodeRepository.certificate(name: String, key: PublicKey): List<X509Certificate> {
    val pairing = checkNotNull(current.value.pairing) { "sem computador emparelhado" }
    return listOf(client.certificate(pairing, name, key), Certificates.parseCa(pairing.peerCa))
}

fun NodeRepository.identify(address: String) = client.identity(address)

fun NodeRepository.checkChannels() {
    val pairing = current.value.pairing?.takeIf { it.usable() } ?: return
    channels.update { it.copy(checking = true) }
    val results = probe.check(pairing)
    channels.value = ChannelsState(results, dialer.lastChannel ?: link.value?.channel)
}

fun NodeRepository.refreshVpnGrant() {
    val pairing = current.value.pairing?.takeIf { it.usable() } ?: return
    vpnGrant.value = client.vpnGrant(pairing)
}

/** Pede a VPN ao dono; já permitida, só muda o país ("" = automático). */
fun NodeRepository.requestVpn(country: String) {
    val pairing = checkNotNull(current.value.pairing) { "sem computador emparelhado" }
    vpnGrant.value = client.requestVpn(pairing, country)
}

fun NodeRepository.refreshPortal() = withPortal(client::portal)

fun NodeRepository.redeemVoucher(code: String) = withPortal { client.redeemVoucher(it, code) }

fun NodeRepository.markRead(message: String) = withPortal { client.markRead(it, message) }

private fun NodeRepository.withPortal(ask: (Pairing) -> PortalView) {
    portal.value = ask(current.value.pairing?.takeIf { it.usable() } ?: return)
}
