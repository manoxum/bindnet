package com.bindnet.node.core.vpn

import com.bindnet.node.core.pairing.accept
import com.bindnet.node.core.pairing.toHex
import com.bindnet.node.core.peer.PeerException
import com.bindnet.node.core.tunnel.Ipv4
import com.bindnet.node.core.tunnel.VirtualNetwork
import java.io.ByteArrayInputStream
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Test

class ServerVpnTest {
    private fun routed(address: String): Boolean {
        val ip = Ipv4.parse(address)
        return VirtualNetwork.internetRoutes().count { (net, prefix) -> (net xor ip) ushr (32 - prefix) == 0 } == 1
    }

    @Test
    fun `leva a internet e deixa as redes locais`() {
        listOf("1.1.1.1", "8.8.8.8", "9.255.255.255", "11.0.0.0", "172.15.0.1", "172.32.0.1", "192.167.1.1", "198.17.0.1", "198.20.0.1", "223.255.255.255")
            .forEach { assertTrue(it, routed(it)) }
        listOf("10.0.0.1", "127.0.0.1", "169.254.1.1", "172.16.0.1", "172.31.9.9", "192.168.100.170", "198.18.1.1", "198.19.0.1", "224.0.0.1", "255.255.255.255")
            .forEach { assertFalse(it, routed(it)) }
    }

    @Test
    fun `recusa do computador chega com o motivo`() {
        VpnHandshake.accept(ByteArrayInputStream("HTTP/1.1 101 Switching Protocols\r\nUpgrade: bindnet-vpn\r\n\r\n".toByteArray()))
        val reason = "o dono ainda não permitiu".toByteArray()
        val refused = "HTTP/1.1 403 Forbidden\r\nContent-Length: ${reason.size}\r\n\r\n".toByteArray() + reason
        val error = assertThrows(PeerException::class.java) { VpnHandshake.accept(ByteArrayInputStream(refused)) }
        assertEquals(403, error.status)
        assertEquals("o dono ainda não permitiu", error.message)
    }

    @Test
    fun `moldura igual à do servidor`() {
        assertEquals("000300616263", VpnFrame.encode(VpnFrame.PACKET, "abcd".toByteArray(), 3).toHex())
        assertEquals(77L, VpnFrame.time(VpnFrame.ping(77).copyOfRange(VpnFrame.HEADER, VpnFrame.HEADER + 8)))
    }
}
