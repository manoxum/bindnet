package com.bindnet.node.core.proxy

import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream
import java.io.IOException
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Test

class HttpRequestHeadTest {
    private fun read(text: String) = HttpRequestHead.read(ByteArrayInputStream(text.toByteArray()))

    @Test fun replacesMeshHeadersSentByTheClient() {
        val head = read("GET /a HTTP/1.1\r\nHost: outro.com\r\nx-bindnet-pairing: falso\r\nAccept: */*\r\n\r\n")!!
        val sent = String(head.encode(mapOf("Host" to "app.a.bnet.com", "X-Bindnet-Pairing" to "certo")))
        assertEquals("GET /a HTTP/1.1\r\nHost: app.a.bnet.com\r\nX-Bindnet-Pairing: certo\r\nAccept: */*\r\n\r\n", sent)
    }

    @Test fun keepsPipelinedRequestsApart() {
        val chunked = "4;x=1\r\nabcd\r\n0\r\nT: 1\r\n\r\n"
        val input = ByteArrayInputStream(
            ("POST /1 HTTP/1.1\r\nContent-Length: 3\r\n\r\nabc" +
                "POST /2 HTTP/1.1\r\nTransfer-Encoding: chunked\r\n\r\n$chunked" + "GET /3 HTTP/1.1\r\n\r\n").toByteArray(),
        )
        val bodies = listOf("abc", chunked, "").mapIndexed { index, expected ->
            val head = HttpRequestHead.read(input)!!
            assertEquals("/${index + 1}", head.target)
            expected to ByteArrayOutputStream().also { head.copyBody(input, it) }.toString()
        }
        bodies.forEach { (expected, actual) -> assertEquals(expected, actual) }
        assertNull(HttpRequestHead.read(input))
    }

    @Test fun refusesAmbiguousFraming() {
        for (headers in listOf(
            "Content-Length: 3\r\nTransfer-Encoding: chunked",
            "Content-Length: 3\r\nContent-Length: 4",
            "Content-Length: +3",
            "Transfer-Encoding: gzip, chunked",
            "Content-Length : 3",
        )) assertThrows(headers, IOException::class.java) { read("POST / HTTP/1.1\r\n$headers\r\n\r\n") }
        assertThrows(IOException::class.java) { read("GET / HTTP/1.1\nHost: a\n\n") }
    }

    @Test fun recognisesWebSocketUpgrade() {
        assertTrue(read("GET / HTTP/1.1\r\nConnection: keep-alive, Upgrade\r\nUpgrade: websocket\r\n\r\n")!!.upgrade)
        assertFalse(read("GET / HTTP/1.1\r\nConnection: keep-alive\r\nUpgrade-Insecure-Requests: 1\r\n\r\n")!!.upgrade)
    }
}
