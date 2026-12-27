package com.bindnet.node.core.files

import com.bindnet.node.core.pairing.ProtocolJson
import java.io.IOException
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Test

class FilesTest {
    /** Os mesmos casos de TestCleanName no Go: o nome entra na assinatura. */
    @Test fun cleansNamesLikeTheComputer() {
        assertEquals("passwd", OutgoingFile.cleanName("../../etc/passwd"))
        assertEquals("a.jpg", OutgoingFile.cleanName("C:\\fotos\\a.jpg"))
        assertEquals("ok.txt", OutgoingFile.cleanName("ok\u0000.txt"))
        assertEquals("ficheiro", OutgoingFile.cleanName(".."))
        assertEquals("ficheiro", OutgoingFile.cleanName(" "))
        val long = OutgoingFile.cleanName("é".repeat(300) + ".jpg")
        assertTrue(long.toByteArray().size <= 200 && long.endsWith(".jpg"))
    }

    @Test fun signsNameSizeAndContent() {
        val file = OutgoingFile.of("a.txt") { "abc".byteInputStream() }
        assertEquals("a.txt\n3\nba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", String(file.canonical()))
        assertEquals(String(file.canonical()) + "\nno:celular", String(file.canonical("no:celular")))
        assertThrows(IOException::class.java) { OutgoingFile.of("a.txt") { ByteArray(0).inputStream() } }
    }

    @Test fun knowsTheKindByExtensionOrType() {
        assertEquals(FileKind.IMAGE, FileKind.of("Foto.JPG", "application/octet-stream"))
        assertEquals(FileKind.VIDEO, FileKind.of("sem extensão", "video/mp4"))
        assertEquals(FileKind.DOCUMENT, FileKind.of("contas.xlsx", "application/zip"))
        assertEquals(FileKind.ARCHIVE, FileKind.of("copia", "application/x-tar"))
        assertEquals(FileKind.OTHER, FileKind.of("app.apk", ""))
    }

    @Test fun onlyWhatWasSentHereIsNew() {
        val list = ProtocolJson.decodeFromString<PhoneFileList>(
            """{"files":[{"id":"1","name":"a","sizeBytes":3,"sent":true,"fetched":false,"downloads":0},{"id":"2","name":"b","sizeBytes":3}]}""",
        ).files
        assertTrue(list[0].isNew)
        assertFalse(list[1].isNew)
    }
}
