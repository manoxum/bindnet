package com.bindnet.node.core.pairing

import com.bindnet.node.core.certificates.Certificates
import java.net.HttpURLConnection
import java.net.InetAddress
import java.net.URL
import java.security.KeyPairGenerator
import kotlinx.serialization.encodeToString
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PhoneListenerTest {
    private val me = PeerIdentity("cccccccccccccccccccccccccccccccc", "TCL T774H")
    private val ca = Certificates.toPem(Certificates.createCa("Teste", KeyPairGenerator.getInstance("EC").apply { initialize(256) }.generateKeyPair()))
    private val request = ComputerRequest(
        "0f8fad5b-d9cb-469f-a165-70867728950e", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "Computador",
        channels = listOf("10.0.0.2:8531"), publicKey = PairingCrypto.newKeyPair().publicHex, ca = ca,
        offerEnabled = true, offerServices = listOf("app.local.com"),
    )

    private fun call(port: Int, path: String, body: String? = null): Pair<Int, String> {
        val connection = URL("http://127.0.0.1:$port$path").openConnection() as HttpURLConnection
        if (body != null) {
            connection.doOutput = true
            connection.outputStream.use { it.write(body.toByteArray()) }
        }
        val stream = if (connection.responseCode < 400) connection.inputStream else connection.errorStream
        return connection.responseCode to stream.use { String(it.readBytes()) }
    }

    @Test
    fun respondeABuscaDoComputadorEEntregaUmPedido() {
        var received: ComputerRequest? = null
        PhoneListener(me, 0) { if (received == null) { received = it; true } else false }.use { listener ->
            val (status, info) = call(listener.port, "/discover/info?scan=1")
            assertEquals(200, status)
            assertEquals(me.fingerprint, ProtocolJson.decodeFromString<DiscoverInfo>(info).fingerprint)

            val body = ProtocolJson.encodeToString(request)
            val (accepted, answer) = call(listener.port, "/_bindnet/pairing/inbox", body)
            assertEquals(answer, 200, accepted)
            assertEquals(me, ProtocolJson.decodeFromString<PeerIdentity>(answer))
            // O caminho de onde veio fica à frente dos anunciados.
            assertEquals(listOf("127.0.0.1:8531", "10.0.0.2:8531"), received!!.channels)
            assertEquals(409, call(listener.port, "/_bindnet/pairing/inbox", body).first)
        }
    }

    @Test
    fun recusaPedidosInvalidos() {
        PhoneListener(me, 0) { error("não devia chegar aqui") }.use { listener ->
            assertEquals(400, call(listener.port, "/_bindnet/pairing/inbox", "{}").first)
            assertEquals(400, call(listener.port, "/_bindnet/pairing/inbox", ProtocolJson.encodeToString(request.copy(ca = "x"))).first)
            assertEquals(404, call(listener.port, "/outra").first)
        }
    }

    @Test
    fun soFalaComARedeLocal() {
        assertTrue(PhoneListener.local(InetAddress.getByName("192.168.100.170")))
        assertFalse(PhoneListener.local(InetAddress.getByName("8.8.8.8")))
    }
}
