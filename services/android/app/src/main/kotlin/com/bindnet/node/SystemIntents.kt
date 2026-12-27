package com.bindnet.node

import android.content.Intent
import android.net.Uri
import androidx.activity.result.ActivityResultLauncher
import com.journeyapps.barcodescanner.ScanOptions
import kotlinx.coroutines.launch

internal fun ActivityResultLauncher<ScanOptions>.scan(prompt: String) = launch(
    ScanOptions().setCaptureActivity(QrScannerActivity::class.java).setDesiredBarcodeFormats(ScanOptions.QR_CODE)
        .addExtra("TRY_HARDER", true).setBeepEnabled(false).setOrientationLocked(false).setPrompt(prompt),
)

internal fun shareChooser(uri: Uri, type: String): Intent {
    val send = Intent(Intent.ACTION_SEND).setType(type).putExtra(Intent.EXTRA_STREAM, uri).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
    return Intent.createChooser(send, null)
}
