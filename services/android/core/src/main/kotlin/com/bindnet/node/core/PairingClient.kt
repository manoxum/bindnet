package com.bindnet.node.core

import java.io.IOException
import java.io.OutputStream
import java.net.URLEncoder
import java.security.PublicKey
import java.security.cert.X509Certificate
import java.util.Base64
import java.util.UUID
import javax.net.SocketFactory
import kotlinx.serialization.encodeToString
import okhttp3.Dns
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.RequestBody
import okio.BufferedSink

/** Identidade deste celular na malha. */
data class DeviceIdentity(val fingerprint: String, val name: String, val caPem: String)

/** Último contacto bem-sucedido: por onde foi e quanto demorou. */
data class Link(val channel: String, val millis: Long)

/** API de emparelhamento do computador (services/backend/internal/pairing). */
class PairingClient(dns: Dns = Dns.SYSTEM, sockets: SocketFactory = SocketFactory.getDefault()) {
    internal val http = PeerHttp(dns, sockets)

    @Volatile var link: Link? = null
        private set

    /** Pede o emparelhamento pelo primeiro canal que responda pelo Bindnet esperado. */
    fun request(addresses: List<String>, expectedFingerprint: String?, device: DeviceIdentity): Pairing {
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
    fun accept(request: ComputerRequest, device: DeviceIdentity): Pairing {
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

    fun decline(request: ComputerRequest) {
        firstChannel(undecided(request).route) { http.call(it, "POST", "/${request.id}/decline", ByteArray(0)) }
    }

    private fun undecided(request: ComputerRequest) = Pairing(
        id = request.id, privateKey = "", publicKey = "", peerFingerprint = request.fingerprint, peerName = request.nodeName,
        channels = request.channels.mapNotNull(Channel::normalize).filterNot(Channel::isGateway),
        gateway = Channel.normalize(request.gateway).orEmpty(), issuer = false,
    )

    fun identity(channel: String): PeerIdentity = decode(http.call(channel, "GET", "/identity").body)

    /** Decisão do dono: o celular não recebe ligações, por isso consulta. */
    fun decision(pairing: Pairing): AcceptReply =
        firstChannel(pairing.route) { decode(http.call(it, "GET", "/${pairing.id}/accept").body) }

    /**
     * Estado assinado. Só uma resposta com assinatura válida muda canais, CA e
     * oferta; sem ela só conta o fim, e apenas do Bindnet esperado.
     */
    fun sync(pairing: Pairing): Pairing = try {
        firstChannel(pairing.route) { channel -> syncChannel(channel, pairing) }
    } catch (error: PeerException) {
        if (error.status in setOf(404, 410) && peerAnswers(pairing)) {
            pairing.copy(ended = "o computador já não reconhece este emparelhamento")
        } else throw error
    }

    /** Tempo de resposta do computador neste canal; só conta uma resposta assinada por ele. */
    fun reach(channel: String, pairing: Pairing): Long {
        val suffix = "/${pairing.id}/status"
        val (reply, elapsed) = timed { http.call(channel, "GET", suffix, pairing = pairing) }
        verify(reply, suffix, pairing)
        return elapsed
    }

    private fun <T> timed(block: () -> T): Pair<T, Long> {
        val started = System.nanoTime()
        return block() to (System.nanoTime() - started) / 1_000_000
    }

    private fun syncChannel(channel: String, pairing: Pairing): Pairing {
        val suffix = "/${pairing.id}/status"
        val (reply, elapsed) = timed { http.call(channel, "GET", suffix, pairing = pairing) }
        val status = decode<StatusMessage>(reply.body)
        if (status.fingerprint != pairing.peerFingerprint) throw IOException("respondeu outro Bindnet")
        if (status.state != PeerState.ACTIVE) return pairing.copy(ended = "o computador terminou o emparelhamento")
        verify(reply, suffix, pairing)
        link = Link(channel, elapsed)
        return pairing.synced(status)
    }

    /** Permissão de VPN deste celular e países disponíveis. */
    fun vpnGrant(pairing: Pairing): VpnGrant = vpnCall("GET", "/${pairing.id}/vpn/grant", null, pairing)

    /** Pede a VPN ao dono ou, já permitida, muda o país ("" = automático). */
    fun requestVpn(pairing: Pairing, country: String): VpnGrant =
        vpnCall("POST", "/${pairing.id}/vpn/request", ProtocolJson.encodeToString(VpnRequest(country)).toByteArray(), pairing)

    /** Certificado de um nome, assinado pela AC do computador (a que o browser confia). */
    fun certificate(pairing: Pairing, name: String, key: PublicKey): X509Certificate {
        val body = ProtocolJson.encodeToString(CertificateRequest(name, Base64.getEncoder().encodeToString(key.encoded))).toByteArray()
        val reply = decode<CertificateReply>(signedCall("POST", "/${pairing.id}/certificate", body, pairing))
        return Certificates.parse(reply.certificate).also { it.verify(Certificates.parseCa(pairing.peerCa).publicKey) }
    }

    fun portal(pairing: Pairing): PortalView = decode(signedCall("GET", "/${pairing.id}/portal", null, pairing))

    fun redeemVoucher(pairing: Pairing, code: String): PortalView =
        decode(signedCall("POST", "/${pairing.id}/portal/redeem", ProtocolJson.encodeToString(VoucherRequest(code)).toByteArray(), pairing))

    fun markRead(pairing: Pairing, message: String): PortalView =
        decode(signedCall("POST", "/${pairing.id}/portal/read", ProtocolJson.encodeToString(ReadRequest(message)).toByteArray(), pairing))

    /** O que o computador tem para este celular. */
    fun files(pairing: Pairing): List<PhoneFile> = firstChannel(pairing.route) {
        decode<PhoneFileList>(http.call(it, "GET", "/${pairing.id}/files/shared", pairing = pairing).body).files
    }

    /** Os outros nós da malha; 404 num computador antigo, 403 sem autorização do dono. */
    fun meshNodes(pairing: Pairing): MeshNodes = firstChannel(pairing.route) {
        decode(http.call(it, "GET", "/${pairing.id}/files/nodes", pairing = pairing).body)
    }

    /** O que outro computador da malha partilha. */
    fun nodeFiles(pairing: Pairing, node: String): List<PhoneFile> = firstChannel(pairing.route) {
        decode<PhoneFileList>(http.call(it, "GET", "/${pairing.id}/files/nodes/$node/shared", pairing = pairing).body).files
    }

    /** Deixa, ou não, os outros nós enviarem ficheiros a este celular. */
    fun setMeshVisible(pairing: Pairing, visible: Boolean) {
        val body = ProtocolJson.encodeToString(MeshVisibility(visible)).toByteArray()
        firstChannel(pairing.route) { http.call(it, "POST", "/${pairing.id}/files/visibility", body, pairing) }
    }

    /** Envia ao computador, onde o dono ainda o tem de aceitar, ou por ele a outro nó (to). */
    fun sendFile(pairing: Pairing, file: OutgoingFile, to: String = "", progress: (Long) -> Unit) {
        val target = if (to.isEmpty()) "" else "&to=${URLEncoder.encode(to, "UTF-8")}"
        val query = "?name=${URLEncoder.encode(file.name, "UTF-8")}&size=${file.size}$target"
        firstChannel(pairing.route) { channel ->
            val content = object : RequestBody() {
                override fun contentType() = "application/octet-stream".toMediaType()
                override fun contentLength() = file.size
                override fun writeTo(sink: BufferedSink) {
                    file.open().use { it.copyCounting(sink.outputStream(), progress) }
                }
            }
            http.stream(channel, "PUT", "/${pairing.id}/files/inbox", pairing, query, content, file.canonical(to)) {}
        }
    }

    /** Descarrega um ficheiro, do computador ou de outro nó; se um canal cair a meio, recomeça no seguinte. */
    fun fetchFile(pairing: Pairing, id: String, node: String = "", open: () -> OutputStream, progress: (Long) -> Unit) = firstChannel(pairing.route) { channel ->
        val source = if (node.isEmpty()) "shared" else "nodes/$node/shared"
        http.stream(channel, "GET", "/${pairing.id}/files/$source/$id", pairing) { response ->
            open().use { response.body!!.byteStream().copyCounting(it, progress) }
        }
    }

    internal fun signedCall(method: String, suffix: String, body: ByteArray?, pairing: Pairing): ByteArray =
        firstChannel(pairing.route) { channel ->
            val reply = http.call(channel, method, suffix, body, pairing)
            verify(reply, suffix, pairing)
            reply.body
        }

    private fun vpnCall(method: String, suffix: String, body: ByteArray?, pairing: Pairing): VpnGrant = try {
        decode(signedCall(method, suffix, body, pairing))
    } catch (error: PeerException) {
        throw if (error.status == 404 || error.status == 405) IOException(VpnHandshake.OLD_SERVER) else error
    }

    private fun verify(reply: Reply, suffix: String, pairing: Pairing) {
        val refused = PairingCrypto.verify(
            pairing.sharedKey, PairingCrypto.RESPONSE_METHOD, PeerHttp.SIGNED_PREFIX + suffix,
            reply.timestamp, reply.signature, reply.body, now(),
        )
        if (refused != null) throw IOException(refused)
    }

    /** Cancela o pedido pendente ou revoga (assinado) o emparelhamento ativo. */
    fun end(pairing: Pairing) {
        val action = if (pairing.active) "/revoke" else "/cancel"
        firstChannel(pairing.route) { http.call(it, "POST", "/${pairing.id}$action", ByteArray(0), pairing) }
    }

    private fun peerAnswers(pairing: Pairing) =
        pairing.route.any { runCatching { identity(it).fingerprint == pairing.peerFingerprint }.getOrDefault(false) }

    /** Tenta os canais por ordem; uma recusa (4xx) só conta se nenhum servir. */
    internal fun <T> firstChannel(channels: List<String>, attempt: (String) -> T): T {
        var refusal: PeerException? = null
        val failures = mutableListOf<String>()
        for (channel in channels) {
            try {
                return attempt(channel)
            } catch (error: PeerException) {
                if (error.status < 500 && refusal == null) refusal = error
                failures += "$channel: ${error.message}"
            } catch (error: IOException) {
                failures += "$channel: ${error.message}"
            } catch (error: IllegalArgumentException) {
                failures += "$channel: resposta inválida"
            }
        }
        throw refusal ?: IOException("O computador não respondeu (${failures.joinToString("; ").ifEmpty { "nenhum canal conhecido" }})")
    }

    private inline fun <reified T> decode(body: ByteArray): T = ProtocolJson.decodeFromString(String(body, Charsets.UTF_8))

    private fun now() = System.currentTimeMillis() / 1000
}
