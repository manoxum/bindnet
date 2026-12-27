package com.bindnet.node.state

import android.content.Context
import com.bindnet.node.core.pairing.ComputerRequest
import com.bindnet.node.core.pairing.Link
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.pairing.PairingClient
import com.bindnet.node.core.pairing.PeerState
import com.bindnet.node.core.pairing.VpnGrant
import com.bindnet.node.core.pairing.accept
import com.bindnet.node.core.pairing.decline
import com.bindnet.node.core.pairing.request
import com.bindnet.node.core.peer.ChannelDialer
import com.bindnet.node.core.peer.ChannelProbe
import com.bindnet.node.core.portal.PortalView
import com.bindnet.node.model.setHidden
import com.bindnet.node.net.UnderlyingNetwork
import java.util.concurrent.Executors
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import okhttp3.Dns

/**
 * Estado do nó: a identidade deste celular e o emparelhamento com o único computador
 * que ele usa. As operações falam com a rede: chamar fora da thread principal.
 */
class NodeRepository(context: Context) {
    val network = UnderlyingNetwork(context)
    private val store = NodeStore(context)
    private val visibility = NodeVisibility(context, store)
    internal val client = PairingClient(object : Dns {
        override fun lookup(hostname: String) = network.resolve(hostname)
    }, network.sockets)
    private val pool = Executors.newCachedThreadPool()

    /** Escolha do canal, partilhada pelo túnel e pelos testes. */
    val dialer = ChannelDialer(network, pool)
    internal val probe = ChannelProbe(pool) { channel, pairing ->
        client.reach(channel, pairing).also { dialer.probe(channel, pairing) }
    }
    val current: StateFlow<NodeState> = store.current

    /** Última falha a falar com o computador ("" quando o último contacto correu bem). */
    val contactError = MutableStateFlow("")

    /** Canal e tempo de resposta do último contacto. */
    val link = MutableStateFlow<Link?>(null)

    val channels = MutableStateFlow(ChannelsState())

    /** Permissão de VPN dada pelo computador; null enquanto não se sabe. */
    val vpnGrant = MutableStateFlow<VpnGrant?>(null)

    /** Portal do hotspot; null enquanto o computador não respondeu. */
    val portal = MutableStateFlow<PortalView?>(null)

    /** Pedido de um computador à espera da pessoa. */
    val incoming get() = visibility.incoming

    /** Nome com que o computador vê este celular na rede; vazio se não pode ser encontrado. */
    val visibleAs get() = visibility.visibleAs

    /** Emparelhamento em vigor, ou null. */
    fun usablePairing(): Pairing? = store.usablePairing()

    fun setHidden(value: Boolean) = visibility.setHidden(value)

    fun listen(on: Boolean) = visibility.listen(on)

    internal fun deviceName(): String = store.deviceName()

    fun acceptIncoming(request: ComputerRequest) {
        check(current.value.pairing == null) { "Este celular já está ligado a um computador." }
        store.save(current.value.copy(pairing = client.accept(request, store.device())))
        contactError.value = ""
    }

    fun declineIncoming(request: ComputerRequest) = client.decline(request)

    /** Pede o emparelhamento; só há um computador, por isso não pode haver outro. */
    fun requestPairing(addresses: List<String>, fingerprint: String) {
        check(current.value.pairing == null) { "Este celular já está ligado a um computador." }
        store.save(current.value.copy(pairing = client.request(addresses, fingerprint, store.device())))
        contactError.value = ""
    }

    /** Vê se o dono já decidiu; devolve o motivo quando o pedido terminou. */
    fun checkDecision(): String? {
        val pending = current.value.pairing?.takeIf { !it.active } ?: return null
        val reply = client.decision(pending)
        val accept = reply.accept
        when {
            accept != null -> store.update(pending.id) { it.accepted(accept) }
            reply.state != PeerState.PENDING && reply.state != PeerState.ACTIVE -> {
                forget()
                return "O pedido foi recusado no computador."
            }
        }
        return null
    }

    /** Atualiza serviços, canais e validade a partir do status assinado. */
    fun sync() {
        val pairing = current.value.pairing?.takeIf { it.active } ?: return
        runCatching { client.sync(pairing) }
            .onSuccess { fresh ->
                contactError.value = ""
                link.value = client.link
                if (fresh != pairing) store.update(pairing.id) { fresh }
            }
            .onFailure { contactError.value = it.message ?: "sem resposta" }
    }

    fun setWanted(value: Boolean) = store.modify { it.copy(wanted = value) }

    fun setServerVpn(value: Boolean) = store.modify { it.copy(serverVpn = value) }

    fun toggleFavorite(name: String) = store.modify {
        it.copy(favorites = if (name in it.favorites) it.favorites - name else it.favorites + name)
    }

    /** Guarda (ou, vazia, esquece) a senha de acesso ao computador emparelhado. */
    fun rememberPassword(id: String, password: String) = store.update(id) { it.copy(accessPassword = password) }

    /** Desliga-se do computador; devolve false se ele não pôde ser avisado. */
    fun unpair(): Boolean {
        val pairing = current.value.pairing ?: return true
        val told = pairing.ended.isNotEmpty() || runCatching { client.end(pairing) }.isSuccess
        forget()
        return told
    }

    private fun forget() {
        store.save(NodeState(current.value.caPem, hidden = current.value.hidden))
        incoming.value = null
        vpnGrant.value = null
        portal.value = null
        link.value = null
        channels.value = ChannelsState()
    }
}
