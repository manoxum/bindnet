package com.bindnet.node

import android.content.Context
import android.os.Build
import com.bindnet.node.core.Certificates
import com.bindnet.node.core.ChannelDialer
import com.bindnet.node.core.ChannelHealth
import com.bindnet.node.core.ChannelProbe
import com.bindnet.node.core.ComputerRequest
import com.bindnet.node.core.DeviceIdentity
import com.bindnet.node.core.Link
import com.bindnet.node.core.Pairing
import com.bindnet.node.core.PairingClient
import com.bindnet.node.core.PairingCrypto
import com.bindnet.node.core.PeerIdentity
import com.bindnet.node.core.PeerState
import com.bindnet.node.core.PhoneListener
import com.bindnet.node.core.PortalView
import com.bindnet.node.core.ProtocolJson
import com.bindnet.node.core.VpnGrant
import com.bindnet.node.core.toHex
import com.bindnet.node.net.AwakeWifi
import com.bindnet.node.net.UnderlyingNetwork
import java.security.PublicKey
import java.security.cert.X509Certificate
import java.util.concurrent.Executors
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import okhttp3.Dns

@Serializable
data class NodeState(
    val caPem: String,
    val pairing: Pairing? = null,
    /** O utilizador quer a ligação ligada (só um «Desligar» a apaga). */
    val wanted: Boolean = true,
    /** Internet deste celular pela VPN do computador. */
    val serverVpn: Boolean = false,
    val favorites: Set<String> = emptySet(),
    /** Não se deixa encontrar pelos computadores da rede. */
    val hidden: Boolean = false,
)

/** Último teste aos canais; active é o que leva os serviços agora. */
data class ChannelsState(val results: List<ChannelHealth> = emptyList(), val active: String? = null, val checking: Boolean = false) {
    val working: Int get() = results.count { it.working }
}

/**
 * Estado do nó: a identidade deste celular e o emparelhamento com o único computador
 * que ele usa. As operações falam com a rede: chamar fora da thread principal.
 */
class NodeRepository(context: Context) {
    val network = UnderlyingNetwork(context)
    private val store = SecretStore(context)
    internal val client = PairingClient(object : Dns {
        override fun lookup(hostname: String) = network.resolve(hostname)
    }, network.sockets)
    private val pool = Executors.newCachedThreadPool()

    /** Escolha do canal, partilhada pelo túnel e pelos testes. */
    val dialer = ChannelDialer(network, pool)
    private val probe = ChannelProbe(pool) { channel, pairing ->
        client.reach(channel, pairing).also { dialer.probe(channel, pairing) }
    }
    private val state = MutableStateFlow(load())

    val current: StateFlow<NodeState> = state.asStateFlow()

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
    val incoming = MutableStateFlow<ComputerRequest?>(null)

    /** Nome com que o computador vê este celular na rede; vazio se não pode ser encontrado. */
    val visibleAs = MutableStateFlow("")
    private var listener: PhoneListener? = null
    private val wifi = AwakeWifi(context)

    /** Emparelhamento em vigor, ou null. */
    fun usablePairing(): Pairing? = state.value.pairing?.takeIf { it.usable() }

    /** Mostra ou esconde este celular; a escolha fica guardada. */
    @Synchronized
    fun setHidden(value: Boolean) {
        save(state.value.copy(hidden = value))
        listen(!value)
    }

    /** Deixa-se encontrar na rede local; só sem computador, com o app aberto e sem estar escondido. */
    @Synchronized
    fun listen(on: Boolean) {
        val wanted = on && state.value.pairing == null && !state.value.hidden
        if (wanted == (listener != null)) return
        listener?.close()
        listener = null
        if (wanted) {
            val me = device()
            listener = runCatching { PhoneListener(PeerIdentity(me.fingerprint, me.name)) { incoming.compareAndSet(null, it) } }.getOrNull()
        }
        wifi.set(listener != null)
        visibleAs.value = if (listener != null) deviceName() else ""
    }

    fun acceptIncoming(request: ComputerRequest) {
        check(state.value.pairing == null) { "Este celular já está ligado a um computador." }
        save(state.value.copy(pairing = client.accept(request, device())))
        contactError.value = ""
    }

    fun declineIncoming(request: ComputerRequest) = client.decline(request)

    /** Certificado (e a AC) com que este celular mostra um serviço ao browser. */
    fun certificate(name: String, key: PublicKey): List<X509Certificate> {
        val pairing = checkNotNull(state.value.pairing) { "sem computador emparelhado" }
        return listOf(client.certificate(pairing, name, key), Certificates.parseCa(pairing.peerCa))
    }

    fun identify(address: String) = client.identity(address)

    /** Pede o emparelhamento; só há um computador, por isso não pode haver outro. */
    fun requestPairing(addresses: List<String>, fingerprint: String) {
        check(state.value.pairing == null) { "Este celular já está ligado a um computador." }
        save(state.value.copy(pairing = client.request(addresses, fingerprint, device())))
        contactError.value = ""
    }

    /** Vê se o dono já decidiu; devolve o motivo quando o pedido terminou. */
    fun checkDecision(): String? {
        val pending = state.value.pairing?.takeIf { !it.active } ?: return null
        val reply = client.decision(pending)
        val accept = reply.accept
        when {
            accept != null -> update(pending.id) { it.accepted(accept) }
            reply.state != PeerState.PENDING && reply.state != PeerState.ACTIVE -> {
                forget()
                return "O pedido foi recusado no computador."
            }
        }
        return null
    }

    /** Atualiza serviços, canais e validade a partir do status assinado. */
    fun sync() {
        val pairing = state.value.pairing?.takeIf { it.active } ?: return
        runCatching { client.sync(pairing) }
            .onSuccess { fresh ->
                contactError.value = ""
                link.value = client.link
                if (fresh != pairing) update(pairing.id) { fresh }
            }
            .onFailure { contactError.value = it.message ?: "sem resposta" }
    }

    fun checkChannels() {
        val pairing = state.value.pairing?.takeIf { it.usable() } ?: return
        channels.update { it.copy(checking = true) }
        val results = probe.check(pairing)
        channels.value = ChannelsState(results, dialer.lastChannel ?: link.value?.channel)
    }

    fun refreshVpnGrant() {
        val pairing = state.value.pairing?.takeIf { it.usable() } ?: return
        vpnGrant.value = client.vpnGrant(pairing)
    }

    /** Pede a VPN ao dono; já permitida, só muda o país ("" = automático). */
    fun requestVpn(country: String) {
        val pairing = checkNotNull(state.value.pairing) { "sem computador emparelhado" }
        vpnGrant.value = client.requestVpn(pairing, country)
    }

    fun refreshPortal() = withPortal(client::portal)

    fun redeemVoucher(code: String) = withPortal { client.redeemVoucher(it, code) }

    fun markRead(message: String) = withPortal { client.markRead(it, message) }

    private fun withPortal(ask: (Pairing) -> PortalView) {
        portal.value = ask(state.value.pairing?.takeIf { it.usable() } ?: return)
    }

    @Synchronized
    fun setWanted(value: Boolean) = save(state.value.copy(wanted = value))

    @Synchronized
    fun setServerVpn(value: Boolean) = save(state.value.copy(serverVpn = value))

    @Synchronized
    fun toggleFavorite(name: String) {
        val favorites = state.value.favorites
        save(state.value.copy(favorites = if (name in favorites) favorites - name else favorites + name))
    }

    /** Guarda (ou, vazia, esquece) a senha de acesso ao computador emparelhado. */
    fun rememberPassword(id: String, password: String) = update(id) { it.copy(accessPassword = password) }

    /** Desliga-se do computador; devolve false se ele não pôde ser avisado. */
    fun unpair(): Boolean {
        val pairing = state.value.pairing ?: return true
        val told = pairing.ended.isNotEmpty() || runCatching { client.end(pairing) }.isSuccess
        forget()
        return told
    }

    private fun forget() {
        save(NodeState(state.value.caPem, hidden = state.value.hidden))
        incoming.value = null
        vpnGrant.value = null
        portal.value = null
        link.value = null
        channels.value = ChannelsState()
    }

    @Synchronized
    private fun update(id: String, change: (Pairing) -> Pairing) {
        val pairing = state.value.pairing?.takeIf { it.id == id } ?: return
        save(state.value.copy(pairing = change(pairing)))
    }

    @Synchronized
    private fun save(value: NodeState) {
        store.write(ProtocolJson.encodeToString(value).toByteArray())
        state.value = value
    }

    private fun load(): NodeState {
        val saved = store.read()?.let { runCatching { ProtocolJson.decodeFromString<NodeState>(String(it)) }.getOrNull() }
        if (saved != null && store.caKey() != null) return saved
        val certificate = Certificates.createCa("Bindnet ${deviceName()}".take(64), store.newCaKeys())
        val fresh = NodeState(Certificates.toPem(certificate))
        store.write(ProtocolJson.encodeToString(fresh).toByteArray())
        return fresh
    }

    private fun device(): DeviceIdentity {
        val pem = state.value.caPem
        return DeviceIdentity(PairingCrypto.sha256(Certificates.parse(pem).encoded).toHex(), deviceName(), pem)
    }

    internal fun deviceName(): String =
        if (Build.MODEL.startsWith(Build.MANUFACTURER, ignoreCase = true)) Build.MODEL else "${Build.MANUFACTURER} ${Build.MODEL}"
}
