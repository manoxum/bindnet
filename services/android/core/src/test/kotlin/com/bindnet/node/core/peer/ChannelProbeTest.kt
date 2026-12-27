package com.bindnet.node.core.peer

import com.bindnet.node.core.pairing.Pairing
import java.io.IOException
import java.net.SocketTimeoutException
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import javax.net.ssl.SSLHandshakeException
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class ChannelProbeTest {
    private val pairing = Pairing(
        id = "a", privateKey = "", publicKey = "", peerFingerprint = "f", peerName = "pc",
        channels = listOf("192.168.1.5:8531", "10.0.0.9:8531"), gateway = "https://g.example",
    )

    @Test
    fun testaTodosAoMesmoTempoEMantemAOrdem() {
        val pool = Executors.newCachedThreadPool()
        val together = CountDownLatch(3)
        val result = ChannelProbe(pool) { channel, _ ->
            together.countDown()
            check(together.await(5, TimeUnit.SECONDS)) { "em série" }
            if (channel.startsWith("10.")) throw IOException("x", SocketTimeoutException())
            12
        }.check(pairing)
        pool.shutdownNow()
        assertEquals(pairing.route, result.map { it.channel })
        assertEquals(setOf("192.168.1.5:8531", "https://g.example"), result.filter { it.working }.map { it.channel }.toSet())
        assertEquals("Sem resposta nesta rede", result.first { !it.working }.reason)
    }

    @Test
    fun outroEquipamentoNaoContaComoCanal() {
        assertTrue("outro equipamento" in ChannelProbe.explain(IOException("x", SSLHandshakeException("y"))))
        assertTrue("recusou" in ChannelProbe.explain(PeerException(403, "não")))
    }
}
