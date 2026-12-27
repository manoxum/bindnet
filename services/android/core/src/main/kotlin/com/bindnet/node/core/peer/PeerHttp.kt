package com.bindnet.node.core.peer

import com.bindnet.node.core.Channel
import com.bindnet.node.core.DIRECT_DOMAIN
import com.bindnet.node.core.pairing.Pairing
import com.bindnet.node.core.pairing.PairingCrypto
import com.bindnet.node.core.pairing.request
import java.io.IOException
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.TimeUnit
import javax.net.SocketFactory
import okhttp3.Dns
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response

class PeerException(val status: Int, message: String) : IOException(message)

internal class Reply(val body: ByteArray, val timestamp: String?, val signature: String?)

/**
 * Pedidos à API de emparelhamento. Já emparelhado, a rede local também vai por
 * TLS com a CA do computador: o hotspot desvia a porta 80 de quem ficou sem
 * crédito, e é aí que o portal faz falta.
 */
internal class PeerHttp(private val dns: Dns, sockets: SocketFactory, private val directPort: Int = 443) {
    private val http = OkHttpClient.Builder()
        .dns(dns)
        .socketFactory(sockets)
        .connectTimeout(4, TimeUnit.SECONDS)
        .callTimeout(15, TimeUnit.SECONDS)
        .followRedirects(false)
        .build()
    private val direct = ConcurrentHashMap<Pair<String, String>, OkHttpClient>()

    fun call(channel: String, method: String, suffix: String, body: ByteArray? = null, pairing: Pairing? = null): Reply {
        val signed = pairing?.takeIf { it.active }
        val content = body?.toRequestBody("application/json".toMediaType())
        val request = request(channel, method, suffix, "", content, signed, body)
        return client(channel, signed).newCall(request).execute().use { response ->
            val data = small(response)
            Reply(data, response.header(PairingCrypto.HEADER_TIMESTAMP), response.header(PairingCrypto.HEADER_SIGNATURE))
        }
    }

    /**
     * Transferência em fluxo: sem limite total, só o de ficar parada. A leitura
     * espera mais: o computador só responde depois de entregar a outro nó.
     */
    fun <T> stream(
        channel: String, method: String, suffix: String, pairing: Pairing,
        query: String = "", content: RequestBody? = null, signed: ByteArray? = null, read: (Response) -> T,
    ): T {
        val client = client(channel, pairing).newBuilder()
            .callTimeout(0, TimeUnit.SECONDS).readTimeout(10, TimeUnit.MINUTES).writeTimeout(60, TimeUnit.SECONDS).build()
        return client.newCall(request(channel, method, suffix, query, content, pairing, signed)).execute().use { response ->
            if (!response.isSuccessful) small(response)
            read(response)
        }
    }

    private fun request(
        channel: String, method: String, suffix: String, query: String, content: RequestBody?, pairing: Pairing?, signed: ByteArray?,
    ): Request {
        val secure = pairing != null && !Channel.isGateway(channel)
        val base = if (secure) "https://$DIRECT_DOMAIN:$directPort/_bindnet/pairing" else Channel.pairingBase(channel)
        val request = Request.Builder().url(base + suffix + query).method(method, content)
        if (!Channel.isGateway(channel)) request.header("Host", DIRECT_DOMAIN)
        pairing?.let { sign(request, it, method, suffix, signed) }
        return request.build()
    }

    private fun client(channel: String, pairing: Pairing?) =
        if (pairing != null && !Channel.isGateway(channel)) directClient(Channel.host(channel), pairing.peerCa) else http

    private fun small(response: Response): ByteArray {
        val source = response.body!!.source()
        source.request(MAX_BODY + 1)
        if (source.buffer.size > MAX_BODY) throw IOException("resposta demasiado grande")
        val data = source.buffer.readByteArray()
        if (!response.isSuccessful) {
            throw PeerException(response.code, String(data).trim().take(300).ifEmpty { "HTTP ${response.code}" })
        }
        return data
    }

    /** O nome do certificado é o do canal direto; o endereço é o do canal. */
    private fun directClient(host: String, ca: String): OkHttpClient = direct.getOrPut(host to ca) {
        val trust = PeerTrust(ca)
        http.newBuilder()
            .dns(object : Dns {
                override fun lookup(hostname: String) = dns.lookup(host)
            })
            .sslSocketFactory(trust.sockets, trust.manager)
            .build()
    }

    private fun sign(request: Request.Builder, pairing: Pairing, method: String, suffix: String, body: ByteArray?) {
        val timestamp = System.currentTimeMillis() / 1000
        request.header(PairingCrypto.HEADER_ID, pairing.id)
        request.header(PairingCrypto.HEADER_TIMESTAMP, timestamp.toString())
        request.header(
            PairingCrypto.HEADER_SIGNATURE,
            PairingCrypto.sign(pairing.sharedKey, method, SIGNED_PREFIX + suffix, timestamp, body ?: ByteArray(0)),
        )
    }

    companion object {
        /** O caminho assinado é sempre o canónico, também pelo gateway. */
        const val SIGNED_PREFIX = "/api/mesh/pairing"
        private const val MAX_BODY = 256L * 1024
    }
}
