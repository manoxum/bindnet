package com.bindnet.node

import android.app.Application
import android.net.Uri
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.bindnet.node.core.Channel
import com.bindnet.node.core.ComputerRequest
import com.bindnet.node.core.FoundPeer
import com.bindnet.node.core.Invite
import com.bindnet.node.core.LanScanner
import com.bindnet.node.core.PortalCode
import com.bindnet.node.core.VpnGrant
import com.bindnet.node.vpn.BindnetVpnService
import java.net.HttpURLConnection
import java.net.InetAddress
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** Computador proposto (QR, busca ou endereço), à espera de confirmação. */
data class Proposal(val name: String, val fingerprint: String, val addresses: List<String>)

data class UiState(
    val busy: Boolean = false,
    val message: String? = null,
    val proposal: Proposal? = null,
    val searching: Boolean = false,
    /** null = ainda não procurou na rede. */
    val found: List<FoundPeer>? = null,
    val caInstalled: Boolean = true,
    /** O Android só deixa instalar a AC pelas definições (11 ou mais recente). */
    val caManual: Boolean = false,
    val privateDns: Boolean = false,
    val vpnError: String = "",
    val portalError: String = "",
    /** Pedir à atividade que ligue já (a permissão de VPN precisa dela). */
    val connectNow: Boolean = false,
    /** Abrir o ecrã dos ficheiros (aviso ou «Partilhar» do Android). */
    val showFiles: Boolean = false,
)

class NodeViewModel(application: Application) : AndroidViewModel(application) {
    val node = (application as BindnetApp).node
    val files = (application as BindnetApp).files
    val control = (application as BindnetApp).control
    val installer = CaInstaller(application)
    private val mutable = MutableStateFlow(UiState(caManual = installer.manual))
    val ui: StateFlow<UiState> = mutable.asStateFlow()

    /** QR lido ou link bindnet:// aberto: nunca emparelha sem confirmação. */
    fun openInvite(text: String) {
        val invite = Invite.parse(text)
        when {
            invite == null -> say("Este QR não é um convite do Bindnet.")
            node.current.value.pairing != null -> say("Este celular já está ligado a um computador. Desligue-o primeiro.")
            else -> mutable.update { it.copy(proposal = Proposal(invite.name, invite.fingerprint, invite.addresses())) }
        }
    }

    fun openAddress(text: String) {
        val address = Channel.normalize(text) ?: return say("Use o IP do computador (192.168.1.10) ou o endereço do gateway (https://…).")
        work {
            val identity = node.identify(address)
            mutable.update { it.copy(proposal = Proposal(identity.nodeName, identity.fingerprint, listOf(address))) }
        }
    }

    fun choose(peer: FoundPeer) {
        val gateway = peer.info.gateway.takeIf { it.isNotEmpty() }?.let(Channel::normalize)
        mutable.update { it.copy(proposal = Proposal(peer.info.nodeName, peer.info.fingerprint, listOfNotNull(peer.address, gateway))) }
    }

    /** Não bloqueia o ecrã: durante a procura já se pode ler o QR. */
    fun searchNetwork() {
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

    fun confirm() {
        val proposal = mutable.value.proposal ?: return
        dismissProposal()
        work { node.requestPairing(proposal.addresses, proposal.fingerprint) }
    }

    fun dismissProposal() = mutable.update { it.copy(proposal = null) }

    /** Enquanto o ecrã está visível: espera a decisão ou refresca os serviços. */
    suspend fun follow() = try {
        connectIfWanted()
        while (true) {
            val pairing = node.current.value.pairing
            withContext(Dispatchers.IO) {
                node.listen(pairing == null)
                refreshDevice()
                if (pairing?.active == true) node.sync()
                else if (pairing != null) runCatching { node.checkDecision() }
                    .onSuccess { reason ->
                        node.contactError.value = ""
                        reason?.let(::say)
                        connectIfWanted()
                    }
                    .onFailure { node.contactError.value = it.message ?: "sem resposta" }
                if (pairing?.active == true) {
                    loadVpnGrant()
                    loadPortal()
                    files.refresh()
                    node.checkChannels()
                }
            }
            val deciding = pairing?.active != true || node.vpnGrant.value?.state == VpnGrant.REQUESTED
            delay(if (deciding) 3_000 else 15_000)
        }
    } finally {
        node.listen(false)
    }

    /** Resposta ao pedido que o computador fez a este celular. */
    fun answer(request: ComputerRequest, accept: Boolean) {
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

    /** Emparelhado quer dizer ligado, a não ser que a pessoa tenha desligado. */
    private fun connectIfWanted() {
        val state = node.current.value
        val wanted = state.wanted && state.pairing?.usable() == true && !BindnetVpnService.connection.value.running
        if (wanted) mutable.update { it.copy(connectNow = true) }
    }

    fun connectAsked() = mutable.update { it.copy(connectNow = false) }

    private fun loadVpnGrant() {
        val error = runCatching { node.refreshVpnGrant() }.exceptionOrNull()?.message.orEmpty()
        mutable.update { it.copy(vpnError = error) }
    }

    private fun loadPortal() {
        val error = runCatching { node.refreshPortal() }.exceptionOrNull()?.message.orEmpty()
        mutable.update { it.copy(portalError = error) }
    }

    fun refreshPortal() {
        viewModelScope.launch(Dispatchers.IO) { loadPortal() }
    }

    /** Código escrito ou lido por QR no portal. */
    fun redeem(text: String) {
        val voucher = PortalCode.parse(text) as? PortalCode.Voucher ?: return say("Este código não é de um voucher (XXXX-XXXX-XXXX).")
        work {
            node.redeemVoucher(voucher.code)
            say("Voucher resgatado: o crédito já está disponível.")
        }
    }

    fun markRead(message: String) = work { node.markRead(message) }

    fun refreshFiles() = viewModelScope.launch(Dispatchers.IO) { files.refresh() }

    /** Os outros nós da malha passam, ou não, a poder enviar ficheiros a este celular. */
    fun setMeshVisible(visible: Boolean) = files.setMeshVisible(visible, ::say)

    fun showFiles(show: Boolean) = mutable.update { it.copy(showFiles = show) }

    /** Ficheiros escolhidos aqui ou partilhados por outra app. */
    fun sendFiles(uris: List<Uri>) {
        if (uris.isNotEmpty()) sending { files.send(uris) }
    }

    /** Texto ou link partilhado por outra app. */
    fun sendText(text: String) = sending { files.sendText(text) }

    private fun sending(send: () -> Unit) {
        if (node.usablePairing() == null) return say("Ligue este celular a um computador para lhe enviar ficheiros.")
        send()
        showFiles(true)
    }

    fun setHidden(hidden: Boolean) {
        viewModelScope.launch(Dispatchers.IO) { node.setHidden(hidden) }
    }

    fun checkChannels() {
        if (node.channels.value.checking) return
        viewModelScope.launch(Dispatchers.IO) { node.checkChannels() }
    }

    fun refreshVpn() {
        viewModelScope.launch(Dispatchers.IO) { loadVpnGrant() }
    }

    fun requestVpn(country: String) = work { node.requestVpn(country) }

    fun setServerVpn(on: Boolean) = work {
        node.setServerVpn(on)
        if (BindnetVpnService.connection.value.running) BindnetVpnService.start(getApplication())
        else if (on) mutable.update { it.copy(connectNow = true) }
    }

    fun toggleFavorite(name: String) {
        viewModelScope.launch(Dispatchers.IO) { node.toggleFavorite(name) }
    }

    fun refreshDevice() {
        val installed = node.current.value.pairing?.peerCa?.takeIf { it.isNotEmpty() }?.let(installer::installed) ?: true
        val privateDns = node.network.privateDnsForced()
        mutable.update { it.copy(caInstalled = installed, privateDns = privateDns) }
    }

    fun unpair() {
        BindnetVpnService.stop(getApplication())
        work {
            if (!node.unpair()) say("Desligado neste celular. O computador não respondeu: termine lá também, em Bindnets.")
            mutable.update { it.copy(found = null) }
        }
    }

    fun say(text: String) = mutable.update { it.copy(message = text) }

    fun messageShown() = mutable.update { it.copy(message = null) }

    private fun work(block: suspend CoroutineScope.() -> Unit) {
        if (mutable.value.busy) return
        mutable.update { it.copy(busy = true) }
        viewModelScope.launch(Dispatchers.IO) {
            try {
                block()
            } catch (error: Exception) {
                say(error.message ?: "Não foi possível concluir.")
            } finally {
                mutable.update { it.copy(busy = false) }
            }
        }
    }
}
