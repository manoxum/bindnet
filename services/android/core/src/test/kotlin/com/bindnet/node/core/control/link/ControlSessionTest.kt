package com.bindnet.node.core.control.link

import com.bindnet.node.core.control.Frame
import com.bindnet.node.core.control.Greeting
import com.bindnet.node.core.control.link.FakeComputer.Companion.PAIRING
import java.net.InetSocketAddress
import java.net.Socket
import java.util.concurrent.LinkedBlockingQueue
import java.util.concurrent.TimeUnit
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ControlSessionTest {
    private val key = ByteArray(32) { 7 }

    private class Seen : ControlListener {
        @Volatile var links = emptyList<LinkInfo>()
        val greetings = LinkedBlockingQueue<Greeting>()
        val frames = LinkedBlockingQueue<Frame>()
        override fun onLinks(links: List<LinkInfo>) { this.links = links }
        override fun onGreeting(greeting: Greeting) { greetings += greeting }
        override fun onFrame(frame: Frame) { frames += frame }

        fun waitFor(what: String, check: (List<LinkInfo>) -> Boolean) {
            repeat(200) { if (check(links)) return else Thread.sleep(25) }
            error("$what: $links")
        }
    }

    private fun session(computer: FakeComputer, seen: Seen, issuer: Boolean?, hosts: List<String> = emptyList()) =
        ControlSession(ControlSecret(PAIRING, key), issuer, hosts, Greeting("Celular", "android"), LoopbackNetwork, seen, computer.port)

    @Test fun connectsByUsbMeasuresAndLeaves(): Unit = FakeComputer(key, issuer = false).use { computer ->
        val seen = Seen()
        val session = session(computer, seen, issuer = true)
        assertEquals("PC", seen.greetings.poll(5, TimeUnit.SECONDS)!!.name)
        seen.waitFor("latência") { it.singleOrNull()?.millis != null }
        assertEquals(Medium.USB, seen.links.single().medium)
        assertTrue(session.send(Frame.motion(3f, -2f)))
        assertEquals(Frame.motion(3f, -2f).data.hex(), computer.next(Frame.MOTION).data.hex())
        session.close()
        computer.next(Frame.LEAVE)
        assertFalse(session.send(Frame.motion(1f, 1f)))
    }

    /** Emparelhamento antigo: não se sabe quem o emitiu. */
    @Test fun findsTheRoleByTrying(): Unit = FakeComputer(key, issuer = true).use { computer ->
        val seen = Seen()
        session(computer, seen, issuer = null).use { seen.waitFor("ligação") { it.isNotEmpty() } }
        assertEquals(listOf(1, 0), List(2) { computer.requests.take()[6].toInt() })
    }

    /** O endereço vem na apresentação; o canal abre-se sem ninguém pedir. */
    @Test fun opensBluetoothAfterTheFirstContact(): Unit = FakeComputer(key, issuer = false, bluetooth = "aa:bb:cc:dd:ee:ff").use { computer ->
        val seen = Seen()
        val asked = LinkedBlockingQueue<String>()
        val wire = { address: String ->
            asked += address
            SocketWire(Socket(), InetSocketAddress("127.0.0.1", computer.port), 2_000)
        }
        ControlSession(ControlSecret(PAIRING, key), true, emptyList(), Greeting("Celular", "android"), LoopbackNetwork, seen, computer.port, wire).use {
            seen.waitFor("Bluetooth") { links -> links.map { it.medium }.toSet() == setOf(Medium.USB, Medium.BLUETOOTH) }
            assertEquals("AA:BB:CC:DD:EE:FF", asked.first())
            assertEquals(setOf(2, 3), List(2) { computer.requests.take()[5].toInt() }.toSet())
        }
    }

    /** Sem rede nem cabo o controle segue pelo Bluetooth. */
    @Test fun failsOverToBluetooth(): Unit = FakeComputer(key, issuer = false, bluetooth = "aa:bb:cc:dd:ee:ff").use { computer ->
        val seen = Seen()
        val wire = { _: String -> SocketWire(Socket(), InetSocketAddress("127.0.0.1", computer.port), 2_000) }
        ControlSession(ControlSecret(PAIRING, key), true, emptyList(), Greeting("Celular", "android"), LoopbackNetwork, seen, computer.port, wire).use { session ->
            seen.waitFor("Bluetooth") { it.size == 2 }
            val clients = List(2) { computer.clients.poll(5, TimeUnit.SECONDS)!! }
            computer.close() // o cabo não volta a ligar-se
            clients.single { it.medium == Medium.USB.code }.socket.close()
            seen.waitFor("só Bluetooth") { links -> links.singleOrNull()?.let { it.medium == Medium.BLUETOOTH && it.active } == true }
            assertTrue(session.send(Frame.motion(5f, 1f)))
            assertEquals(Frame.motion(5f, 1f).data.hex(), computer.next(Frame.MOTION).data.hex())
        }
    }

    @Test fun refusesFilesHere(): Unit = FakeComputer(key, issuer = false).use { computer ->
        val seen = Seen()
        session(computer, seen, issuer = true).use {
            computer.clients.poll(5, TimeUnit.SECONDS)!!.send(Frame(Frame.OFFER, """{"id":4294967295,"name":"a","size":3}""".toByteArray()))
            assertTrue(String(computer.next(Frame.ANSWER).data).startsWith("""{"id":4294967295,"error":"este"""))
        }
    }

    @Test fun requiresHelloFirst(): Unit = FakeComputer(key, issuer = false, hello = false).use { computer ->
        val seen = Seen()
        session(computer, seen, issuer = true).use {
            assertNotNull(computer.clients.poll(5, TimeUnit.SECONDS))
            assertNull(seen.greetings.poll(300, TimeUnit.MILLISECONDS))
            assertTrue(seen.links.isEmpty())
        }
    }

    @Test fun announcedAddressesAreLiteralsAndNotThisPhone() {
        assertEquals("192.168.1.4", announcedHost("192.168.1.4"))
        assertEquals("192.168.1.4", announcedHost("192.168.1.4:8533"))
        assertEquals("fd00::1", announcedHost("[fd00::1]:8533"))
        listOf("127.0.0.1", "::1", "0.0.0.0", "exemplo.com", "", "999.1.1.1").forEach { assertNull(it, announcedHost(it)) }
    }
}
