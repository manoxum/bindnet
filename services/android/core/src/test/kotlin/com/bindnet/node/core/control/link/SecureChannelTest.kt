package com.bindnet.node.core.control.link

import com.bindnet.node.core.control.Frame
import com.bindnet.node.core.control.controlKey
import com.bindnet.node.core.control.link.FakeComputer.Companion.PAIRING
import com.bindnet.node.core.pairing.accept
import java.io.IOException
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket
import kotlin.concurrent.thread
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Test

class SecureChannelTest {
    private val key = ByteArray(32) { it.toByte() }

    private fun dial(computer: FakeComputer, issuer: Boolean = true, key: ByteArray = this.key) =
        SecureChannel.dial(Socket("127.0.0.1", computer.port), Medium.USB.code, issuer, ControlSecret(PAIRING, key))

    /** Vetor partilhado com controlKey no backend. */
    @Test fun derivesTheKeyLikeTheBackend() = assertEquals(
        "0038d00282c611f0ca25a1b687067c850df6fdd36ee6ce98e185cdad88413873",
        controlKey("aa".repeat(32), "00112233445566778899aabbccddeeff").hex(),
    )

    @Test fun talksToAnIndependentServer(): Unit = FakeComputer(key, issuer = false).use { computer ->
        val channel = dial(computer)
        assertEquals(Frame.HELLO, channel.read().kind)
        val large = ByteArray(300_000) { it.toByte() }
        channel.write(Frame(Frame.CLIPBOARD, large))
        channel.write(Frame(Frame.LEAVE))
        assertArrayEquals(large, computer.next(Frame.CLIPBOARD).data)
        assertEquals(0, computer.next(Frame.LEAVE).data.size)
        computer.clients.take().send(Frame(Frame.CLIPBOARD, large))
        assertArrayEquals(large, channel.read().data)
        val request = computer.requests.take()
        assertEquals("424e52430103" + "01" + PAIRING.replace("-", ""), request.copyOf(23).hex())
    }

    @Test fun refusesTheWrongKeyAndTheReflectedRole(): Unit = FakeComputer(key, issuer = false).use { computer ->
        assertThrows(HandshakeRefused::class.java) { dial(computer, key = ByteArray(32)) }
        assertThrows(HandshakeRefused::class.java) { dial(computer, issuer = false) }
    }

    @Test fun refusesAServerWithoutTheKey() {
        ServerSocket(0, 1, InetAddress.getByName("127.0.0.1")).use { server ->
            thread(isDaemon = true) { server.accept().run { getInputStream().readNBytes(87); getOutputStream().write(ByteArray(64) { 1 }) } }
            assertThrows(HandshakeRefused::class.java) {
                SecureChannel.dial(Socket("127.0.0.1", server.localPort), 1, true, ControlSecret(PAIRING, key))
            }
        }
    }

    @Test fun refusesOversizedAndTamperedFrames(): Unit = FakeComputer(key, issuer = false).use { computer ->
        val channel = dial(computer).also { it.read() }
        assertThrows(IOException::class.java) { channel.write(Frame(Frame.CLIPBOARD, ByteArray(Frame.MAX_SIZE))) }
        val raw = computer.clients.take().socket.getOutputStream()
        raw.write(byteArrayOf(0, 0, 0, 20) + ByteArray(20))
        assertThrows(IOException::class.java) { channel.read() }
        raw.write(byteArrayOf(0x7f, 0, 0, 0))
        assertThrows(IOException::class.java) { channel.read() }
    }
}
