package com.bindnet.node.core.tunnel

import java.util.concurrent.LinkedBlockingQueue
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class PacketTest {
    private class FakeDevice : PacketDevice {
        val incoming = LinkedBlockingQueue<ByteArray>()
        val written = LinkedBlockingQueue<ByteArray>()
        override fun read(buffer: ByteArray): Int = incoming.take().let { it.copyInto(buffer); if (it.isEmpty()) -1 else it.size }
        override fun write(packet: ByteArray, length: Int) { written.put(packet.copyOf(length)) }
        fun next(): ByteArray = written.poll(3, TimeUnit.SECONDS)!!
    }

    private val names = NameTable()
    private val device = FakeDevice()
    private val engine = TunEngine(device, DnsResponder(names, { it.endsWith("a.bnet.com") }, { _, _ -> null }), 5000)

    private fun ip(protocol: Int, destination: Int, sourcePort: Int, port: Int, body: ByteArray, flags: Int = Ipv4.SYN): ByteArray {
        val head = if (protocol == Ipv4.TCP) 20 else 8
        val packet = ByteArray(20 + head + body.size)
        packet[0] = 0x45
        Ipv4.put16(packet, 2, packet.size)
        packet[9] = protocol.toByte()
        Ipv4.put32(packet, 12, VirtualNetwork.local)
        Ipv4.put32(packet, 16, destination)
        Ipv4.put16(packet, 20, sourcePort)
        Ipv4.put16(packet, 22, port)
        if (protocol == Ipv4.TCP) { packet[32] = 0x50; packet[33] = flags.toByte() } else Ipv4.put16(packet, 24, 8 + body.size)
        body.copyInto(packet, 20 + head)
        return packet
    }

    private fun question(name: String, type: Int): ByteArray {
        val labels = name.split('.').flatMap { listOf(it.length.toByte()) + it.toByteArray().toList() }
        return byteArrayOf(0x12, 0x34, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0) + labels + byteArrayOf(0, 0, type.toByte(), 0, 1)
    }

    /** A soma sobre o segmento já com o checksum tem de dar 0xffff. */
    private fun transportSum(p: ByteArray): Int {
        var sum = (12 until 20 step 2).sumOf { Ipv4.u16(p, it) } + Ipv4.protocol(p) + p.size - 20
        val padded = if (p.size % 2 == 0) p else p + 0
        for (at in 20 until padded.size step 2) sum += Ipv4.u16(padded, at)
        while (sum > 0xffff) sum = (sum and 0xffff) + (sum ushr 16)
        return sum
    }

    private fun running(block: () -> Unit) {
        val runner = thread { engine.run() }
        try { block() } finally { device.incoming.put(ByteArray(0)); runner.join(3000) }
    }

    @Test fun translatesBothDirectionsOfAConnection() = running {
        val app = names.addressOf("app.a.bnet.com")
        device.incoming.put(ip(Ipv4.TCP, app, 40000, 443, byteArrayOf(1, 2, 3)))
        val toProxy = device.next()
        val natPort = Ipv4.u16(toProxy, 20)
        assertEquals(VirtualNetwork.peer, Ipv4.source(toProxy))
        assertEquals(VirtualNetwork.local, Ipv4.destination(toProxy))
        assertEquals(5000, Ipv4.u16(toProxy, 22))
        assertEquals(0xffff, transportSum(toProxy))
        assertEquals(Flow(40000, app, 443), engine.flowOf(natPort))

        device.incoming.put(ip(Ipv4.TCP, VirtualNetwork.peer, 5000, natPort, ByteArray(0), Ipv4.SYN or Ipv4.ACK))
        val toApp = device.next()
        assertEquals(app, Ipv4.source(toApp))
        assertEquals(443, Ipv4.u16(toApp, 20))
        assertEquals(40000, Ipv4.u16(toApp, 22))
        assertEquals(0xffff, transportSum(toApp))
    }

    @Test fun resetsPortsNobodyServes() = running {
        device.incoming.put(ip(Ipv4.TCP, names.addressOf("app.a.bnet.com"), 40001, 22, ByteArray(0)))
        val reset = device.next()
        assertEquals(Ipv4.RST or Ipv4.ACK, reset[33].toInt())
        assertEquals(1, Ipv4.i32(reset, 28))
        assertEquals(0xffff, transportSum(reset))
        // Segmento solto, sem SYN: também não abre fluxo.
        device.incoming.put(ip(Ipv4.TCP, names.addressOf("app.a.bnet.com"), 40002, 443, ByteArray(0), Ipv4.ACK))
        assertEquals(Ipv4.RST, device.next()[33].toInt())
    }

    @Test fun answersMeshNamesOverUdp() = running {
        device.incoming.put(ip(Ipv4.UDP, VirtualNetwork.dns, 5353, 53, question("App.a.bnet.com", 1)))
        val reply = device.next()
        assertEquals(VirtualNetwork.dns, Ipv4.source(reply))
        assertEquals(5353, Ipv4.u16(reply, 22))
        assertEquals(0xffff, transportSum(reply))
        assertEquals(names.addressOf("app.a.bnet.com"), Ipv4.i32(reply, reply.size - 4))
    }

    @Test fun meshNamesHaveNoIpv6AndOthersAreForwarded() {
        val responder = DnsResponder(names, { it == "app.a.bnet.com" }, { query, _ -> query + 9 })
        assertEquals(0, Ipv4.u16(responder.respond(question("app.a.bnet.com", 28))!!, 6))
        val other = question("exemplo.com", 1)
        assertArrayEquals(other + 9, responder.respond(other))
        val offline = DnsResponder(names, { false }, { _, _ -> null })
        assertEquals(2, offline.respond(other)!![3].toInt() and 0x0f)
        assertNull(DnsQuery.parse(ByteArray(5)))
    }

    @Test fun tablesStayBounded() {
        val table = NameTable(capacity = 4)
        val first = table.addressOf("n0.a.bnet.com")
        repeat(10) { table.addressOf("n$it.a.bnet.com") }
        assertNotEquals("n0.a.bnet.com", table.nameOf(first))
        val flows = FlowTable(capacity = 2)
        val old = flows.open(Flow(1, 1, 443))
        flows.open(Flow(2, 1, 443))
        flows.open(Flow(3, 1, 443))
        assertNull(flows.byPort(old))
    }

    @Test fun ignoresBrokenPackets() {
        assertFalse(Ipv4.valid(ByteArray(10), 10))
        val fragment = ip(Ipv4.TCP, VirtualNetwork.dns, 1, 53, ByteArray(0)).also { Ipv4.put16(it, 6, 0x2000) }
        assertFalse(Ipv4.valid(fragment, fragment.size))
        val whole = ip(Ipv4.TCP, VirtualNetwork.dns, 1, 53, ByteArray(0))
        assertTrue(Ipv4.valid(whole, whole.size))
        assertFalse(Ipv4.valid(whole, whole.size - 1))
    }
}
