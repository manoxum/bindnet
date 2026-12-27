package com.bindnet.node.core.proxy

import java.io.IOException
import java.io.InputStream
import java.io.OutputStream

/** Cabeçalho de um pedido HTTP/1.1 e o tamanho do corpo que o segue. */
class HttpRequestHead private constructor(val method: String, val target: String, private val headers: List<Pair<String, String>>) {
    fun header(name: String): String? = headers.firstOrNull { it.first.equals(name, ignoreCase = true) }?.second

    /** Depois de um upgrade (WebSocket) os bytes deixam de ser HTTP. */
    val upgrade: Boolean
        get() = header("Upgrade") != null && header("Connection").orEmpty().contains("upgrade", ignoreCase = true)

    private val chunked: Boolean get() = header("Transfer-Encoding") != null

    /** Bytes a enviar ao computador, com os cabeçalhos da malha no lugar dos do cliente. */
    fun encode(replace: Map<String, String>): ByteArray {
        val kept = headers.filterNot { (name, _) -> name.equals("Host", true) || name.startsWith("X-Bindnet-", true) }
        val lines = listOf("$method $target HTTP/1.1") + (replace.toList() + kept).map { (name, value) -> "$name: $value" }
        return (lines.joinToString("\r\n") + "\r\n\r\n").toByteArray(Charsets.ISO_8859_1)
    }

    /** Copia o corpo sem o alterar. */
    fun copyBody(input: InputStream, output: OutputStream) {
        if (!chunked) return copyExactly(input, output, contentLength())
        while (true) {
            val line = readLine(input, 4096) ?: throw IOException("corpo interrompido")
            output.write("$line\r\n".toByteArray(Charsets.ISO_8859_1))
            val size = line.substringBefore(';').trim().toLongOrNull(16)?.takeIf { it >= 0 } ?: throw IOException("bloco inválido")
            if (size == 0L) break
            copyExactly(input, output, size + 2)
        }
        do {
            val trailer = readLine(input, 8192) ?: throw IOException("corpo interrompido")
            output.write("$trailer\r\n".toByteArray(Charsets.ISO_8859_1))
        } while (trailer.isNotEmpty())
    }

    private fun contentLength(): Long = header("Content-Length")?.trim()?.toLongOrNull() ?: 0

    companion object {
        private const val MAX_HEAD = 64 * 1024
        private val token = Regex("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")

        /** Lê o próximo pedido; null quando o cliente fechou a ligação. */
        fun read(input: InputStream): HttpRequestHead? {
            val start = readLine(input, MAX_HEAD) ?: return null
            val parts = start.split(' ')
            if (parts.size != 3 || !token.matches(parts[0]) || !parts[2].startsWith("HTTP/1.")) throw IOException("pedido inválido")
            val headers = mutableListOf<Pair<String, String>>()
            var budget = MAX_HEAD - start.length
            while (true) {
                val line = readLine(input, budget) ?: throw IOException("cabeçalho interrompido")
                if (line.isEmpty()) break
                budget -= line.length
                val name = line.substringBefore(':', "")
                if (!token.matches(name)) throw IOException("cabeçalho inválido")
                headers += name to line.substringAfter(':').trim()
            }
            return HttpRequestHead(parts[0], parts[1], headers).also(::checkFraming)
        }

        /** Tamanho ambíguo permitiria esconder um pedido dentro de outro. */
        private fun checkFraming(head: HttpRequestHead) {
            val lengths = head.headers.filter { it.first.equals("Content-Length", true) }
            val encodings = head.headers.filter { it.first.equals("Transfer-Encoding", true) }
            val validLength = lengths.isEmpty() || (lengths.size == 1 && lengths[0].second.let { v -> v.isNotEmpty() && v.all(Char::isDigit) && v.length < 19 })
            val validEncoding = encodings.isEmpty() || (encodings.size == 1 && encodings[0].second.equals("chunked", true) && lengths.isEmpty())
            if (!validLength || !validEncoding) throw IOException("tamanho do corpo ambíguo")
        }

        private fun readLine(input: InputStream, limit: Int): String? {
            val line = StringBuilder()
            while (true) {
                val byte = input.read()
                if (byte < 0) return if (line.isEmpty()) null else throw IOException("ligação interrompida")
                if (byte == '\n'.code) break
                if (line.length >= limit) throw IOException("cabeçalho demasiado grande")
                line.append(byte.toChar())
            }
            if (!line.endsWith('\r')) throw IOException("fim de linha inválido")
            line.setLength(line.length - 1)
            if ('\r' in line || '\u0000' in line) throw IOException("cabeçalho inválido")
            return line.toString()
        }

        private fun copyExactly(input: InputStream, output: OutputStream, size: Long) {
            val buffer = ByteArray(16 * 1024)
            var left = size
            while (left > 0) {
                val read = input.read(buffer, 0, minOf(left, buffer.size.toLong()).toInt())
                if (read < 0) throw IOException("corpo interrompido")
                output.write(buffer, 0, read)
                output.flush()
                left -= read
            }
        }
    }
}
