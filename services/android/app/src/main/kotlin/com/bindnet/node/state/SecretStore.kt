package com.bindnet.node.state

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.AtomicFile
import java.io.File
import java.security.KeyPair
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.PrivateKey
import java.security.spec.ECGenParameterSpec
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/**
 * Guarda o estado cifrado com uma chave do Android Keystore. A chave da CA vive
 * só no Keystore: assina, mas nunca sai do aparelho.
 */
class SecretStore(context: Context) {
    private val file = AtomicFile(File(context.filesDir, "node.bin"))
    private val keystore = KeyStore.getInstance(PROVIDER).apply { load(null) }

    fun read(): ByteArray? = runCatching {
        val data = file.readFully()
        val cipher = Cipher.getInstance(CIPHER)
        cipher.init(Cipher.DECRYPT_MODE, stateKey(), GCMParameterSpec(128, data, 0, IV_SIZE))
        cipher.doFinal(data, IV_SIZE, data.size - IV_SIZE)
    }.getOrNull()

    fun write(value: ByteArray) {
        val cipher = Cipher.getInstance(CIPHER)
        cipher.init(Cipher.ENCRYPT_MODE, stateKey())
        val data = cipher.iv + cipher.doFinal(value)
        val output = file.startWrite()
        try {
            output.write(data)
            file.finishWrite(output)
        } catch (error: Exception) {
            file.failWrite(output)
            throw error
        }
    }

    fun caKey(): PrivateKey? = keystore.getKey(CA_ALIAS, null) as? PrivateKey

    fun newCaKeys(): KeyPair {
        val spec = KeyGenParameterSpec.Builder(CA_ALIAS, KeyProperties.PURPOSE_SIGN)
            .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1"))
            .setDigests(KeyProperties.DIGEST_SHA256)
            .build()
        return KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_EC, PROVIDER).apply { initialize(spec) }.generateKeyPair()
    }

    private fun stateKey(): SecretKey = keystore.getKey(STATE_ALIAS, null) as? SecretKey ?: run {
        val purposes = KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT
        val spec = KeyGenParameterSpec.Builder(STATE_ALIAS, purposes)
            .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
            .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
            .setKeySize(256)
            .build()
        KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, PROVIDER).apply { init(spec) }.generateKey()
    }

    private companion object {
        const val PROVIDER = "AndroidKeyStore"
        const val CIPHER = "AES/GCM/NoPadding"
        const val IV_SIZE = 12
        const val CA_ALIAS = "bindnet-ca"
        const val STATE_ALIAS = "bindnet-state"
    }
}
