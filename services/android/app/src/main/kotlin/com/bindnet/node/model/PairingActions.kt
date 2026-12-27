package com.bindnet.node.model

import androidx.lifecycle.viewModelScope
import com.bindnet.node.core.Channel
import com.bindnet.node.core.Invite
import com.bindnet.node.core.pairing.ComputerRequest
import com.bindnet.node.core.peer.FoundPeer
import com.bindnet.node.core.peer.LanScanner
import com.bindnet.node.scan
import com.bindnet.node.state.identify
import com.bindnet.node.vpn.BindnetVpnService
import java.net.HttpURLConnection
import java.net.InetAddress
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/** QR lido ou link bindnet:// aberto: nunca emparelha sem confirmação. */
fun NodeViewModel.openInvite(text: String) {
    val invite = Invite.parse(text)
    when {
        invite == null -> say("Este QR não é um convite do Bindnet.")
        node.current.value.pairing != null -> say("Este celular já está ligado a um computador. Desligue-o primeiro.")
        else -> mutable.update { it.copy(proposal = Proposal(invite.name, invite.fingerprint, invite.addresses())) }
    }
}

fun NodeViewModel.openAddress(text: String) {
    val address = Channel.normalize(text) ?: return say("Use o IP do computador (192.168.1.10) ou o endereço do gateway (https://…).")
    work {
        val identity = node.identify(address)
        mutable.update { it.copy(proposal = Proposal(identity.nodeName, identity.fingerprint, listOf(address))) }
    }
}

fun NodeViewModel.choose(peer: FoundPeer) {
    val gateway = peer.info.gateway.takeIf { it.isNotEmpty() }?.let(Channel::normalize)
    mutable.update { it.copy(proposal = Proposal(peer.info.nodeName, peer.info.fingerprint, listOfNotNull(peer.address, gateway))) }
}

/** Não bloqueia o ecrã: durante a procura já se pode ler o QR. */
fun NodeViewModel.searchNetwork() {
    if (mutable.value.searching) return
    mutable.update { it.copy(searching = true) }
    viewModelScope.launch(Dispatchers.IO) {
        val found = runCatching {
            // Ao abrir o app, o Android demora um instante a dizer em que Wi-Fi está.
            if (node.network.scanCandidates().isEmpty()) delay(1_500)
            LanScanner.scan(node.network.scanCandidates()) { url ->
                val network = node.network.networkFor(InetAddress.getByName(url.host))
                (network?.openConnection(url) ?: url.openConnection()) as HttpURLConnection
            }
        }.getOrDefault(emptyList())
        mutable.update { it.copy(searching = false, found = found) }
    }
}

fun NodeViewModel.confirm() {
    val proposal = mutable.value.proposal ?: return
    dismissProposal()
    work { node.requestPairing(proposal.addresses, proposal.fingerprint) }
}

fun NodeViewModel.dismissProposal() = mutable.update { it.copy(proposal = null) }

/** Resposta ao pedido que o computador fez a este celular. */
fun NodeViewModel.answer(request: ComputerRequest, accept: Boolean) {
    node.incoming.value = null
    if (!accept) {
        // Sem resposta do computador, o pedido fica por decidir lá e expira ao pedir outro.
        viewModelScope.launch(Dispatchers.IO) { runCatching { node.declineIncoming(request) } }
        return
    }
    work {
        node.acceptIncoming(request)
        connectIfWanted()
    }
}

fun NodeViewModel.unpair() {
    BindnetVpnService.stop(getApplication())
    work {
        if (!node.unpair()) say("Desligado neste celular. O computador não respondeu: termine lá também, em Bindnets.")
        mutable.update { it.copy(found = null) }
    }
}
