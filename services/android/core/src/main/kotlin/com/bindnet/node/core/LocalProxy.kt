package com.bindnet.node.core

import java.io.BufferedInputStream
import java.io.DataInputStream
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.net.ServerSocket
import java.net.Socket
import java.util.concurrent.ExecutorService
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicLong
import javax.net.ssl.SSLSocket

/**
 * Proxy local: termina o TLS das apps com um certificado do computador e leva cada pedido ao
 * computador por outra ligação TLS, com o token do emparelhamento. É o papel do
 * nginx entre dois Bindnets (meshtunnel), dentro do celular.
 */
class LocalProxy(
    private val server: ServerSocket,
    private val pool: ExecutorService,
    private val names: NameTable,
    private val tls: LocalTls,
    private val dialer: ChannelDialer,
    private val dns: DnsResponder,
    private val pairing: () -> Pairing?,
    private val flowOf: (Int) -> Flow?,
    private val traffic: Traffic = Traffic(),
) {
    fun run() {
        while (!server.isClosed) {
            val client = try {
                server.accept()
            } catch (_: IOException) {
                return
            }
            pool.execute { client.use { runCatching { handle(it) } } }
        }
    }

    private fun handle(client: Socket) {
        // Só valem as ligações que passaram pelo túnel: outra app do celular
        // que ligue diretamente a esta porta não chega com o endereço PEER.
        if (client.inetAddress.hostAddress != VirtualNetwork.PEER) return
        val flow = flowOf(client.port) ?: return
        client.tcpNoDelay = true
        client.soTimeout = HANDSHAKE_TIMEOUT_MS
        if (flow.address == VirtualNetwork.dns) return serveDns(client)
        val name = names.nameOf(flow.address) ?: return
        if (flow.port == 80) return redirect(client, name)
        val secure = tls.factoryFor(name).createSocket(client, name, client.port, true) as SSLSocket
        secure.useClientMode = false
        secure.startHandshake()
        secure.use { serve(it, name) }
    }

    private fun serveDns(client: Socket) {
        val input = DataInputStream(client.getInputStream())
        while (true) {
            val answer = dns.respond(DnsForwarder.readFrame(input), tcp = true) ?: return
            client.getOutputStream().write(DnsForwarder.frame(answer))
        }
    }

    private fun redirect(client: Socket, name: String) {
        val head = HttpRequestHead.read(BufferedInputStream(client.getInputStream())) ?: return
        val path = head.target.takeIf { it.startsWith("/") } ?: "/"
        write(client.getOutputStream(), "HTTP/1.1 308 Permanent Redirect\r\nLocation: https://$name$path\r\nCache-Control: no-store\r\n", "")
    }

    private fun serve(client: SSLSocket, name: String) {
        val input = BufferedInputStream(client.inputStream, 16 * 1024)
        client.soTimeout = 0
        var head = HttpRequestHead.read(input) ?: return
        val current = pairing()
        if (current == null || !current.usable() || !current.offers(name)) {
            return fail(client, "403 Forbidden", "O computador já não oferece $name a este celular.")
        }
        val upstream = try {
            dialer.dial(current)
        } catch (error: IOException) {
            return fail(client, "502 Bad Gateway", "Não foi possível chegar ao computador ${current.peerName}. ${error.message}")
        }
        upstream.socket.use { remote ->
            val headers = upstream.headers(name, current.token)
            val finished = AtomicBoolean()
            val responses = pool.submit {
                runCatching { pump(remote.inputStream, client.outputStream, traffic.received) }
                finished.set(true)
                // O computador fechou: acorda a leitura do lado da app.
                closeQuietly(client)
            }
            try {
                val output = CountingOutput(remote.outputStream, traffic.sent)
                while (!finished.get()) {
                    output.write(head.encode(headers))
                    output.flush()
                    head.copyBody(input, output)
                    output.flush()
                    if (head.upgrade) {
                        pump(input, output)
                        break
                    }
                    head = HttpRequestHead.read(input) ?: break
                }
                // A app só fechou o envio: deixa a resposta em curso terminar.
                if (!finished.get()) runCatching { responses.get(HALF_CLOSE_SECONDS, TimeUnit.SECONDS) }
            } finally {
                closeQuietly(remote)
            }
        }
    }

    private fun pump(input: InputStream, output: OutputStream, counter: AtomicLong? = null) {
        val buffer = ByteArray(16 * 1024)
        while (true) {
            val read = input.read(buffer)
            if (read < 0) return
            output.write(buffer, 0, read)
            output.flush()
            counter?.addAndGet(read.toLong())
        }
    }

    private fun fail(client: Socket, status: String, message: String) {
        val text = message.replace("&", "&amp;").replace("<", "&lt;")
        val page = "<!doctype html><html lang=pt><meta charset=utf-8><meta name=viewport content=\"width=device-width\">" +
            "<title>Bindnet</title><body style=\"font:16px system-ui;margin:15vh auto;max-width:32rem;padding:0 1rem\"><h1>Bindnet</h1><p>$text</p>"
        write(client.getOutputStream(), "HTTP/1.1 $status\r\nContent-Type: text/html; charset=utf-8\r\nCache-Control: no-store\r\n", page)
    }

    private fun write(output: OutputStream, head: String, body: String) {
        val data = body.toByteArray()
        output.write("${head}Content-Length: ${data.size}\r\nConnection: close\r\n\r\n".toByteArray() + data)
        output.flush()
    }

    private class CountingOutput(private val target: OutputStream, private val counter: AtomicLong) : OutputStream() {
        override fun write(byte: Int) {
            target.write(byte)
            counter.incrementAndGet()
        }

        override fun write(bytes: ByteArray, offset: Int, length: Int) {
            target.write(bytes, offset, length)
            counter.addAndGet(length.toLong())
        }

        override fun flush() = target.flush()
    }

    private companion object {
        const val HANDSHAKE_TIMEOUT_MS = 15_000
        const val HALF_CLOSE_SECONDS = 60L
    }
}
