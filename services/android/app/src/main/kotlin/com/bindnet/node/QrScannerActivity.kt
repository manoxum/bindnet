package com.bindnet.node

import android.hardware.Camera
import android.os.Bundle
import com.journeyapps.barcodescanner.CameraPreview
import com.journeyapps.barcodescanner.CaptureActivity
import com.journeyapps.barcodescanner.DecoratedBarcodeView
import com.journeyapps.barcodescanner.DecoderFactory

/**
 * Leitor do QR do painel. Foca sem parar e mede a luz ao centro: pela imagem
 * toda, o ecrã escuro à volta fazia a câmara queimar o QR até não se ler.
 */
class QrScannerActivity : CaptureActivity() {
    private lateinit var scanner: DecoratedBarcodeView

    override fun initializeContent(): DecoratedBarcodeView = super.initializeContent().also { scanner = it }

    override fun onCreate(savedInstanceState: Bundle?) {
        // O super cria as definições da câmara a partir do pedido; ela só abre no onResume.
        super.onCreate(savedInstanceState)
        scanner.cameraSettings.isContinuousFocusEnabled = true
        scanner.cameraSettings.isMeteringEnabled = true
        scanner.viewFinder.setLaserVisibility(false)
        scanner.barcodeView.marginFraction = MARGIN
        scanner.barcodeView.decoderFactory = DecoderFactory { QrDecoder() }
        scanner.barcodeView.addStateListener(object : CameraPreview.StateListener {
            override fun previewStarted() = scanner.changeCameraParameters(::darken)
            override fun previewSized() = Unit
            override fun previewStopped() = Unit
            override fun cameraError(error: Exception) = Unit
            override fun cameraClosed() = Unit
        })
    }

    /** Um pouco mais escuro do que a câmara escolhe: um QR queimado perde-se, um escuro lê-se. */
    @Suppress("DEPRECATION")
    private fun darken(parameters: Camera.Parameters): Camera.Parameters = parameters.apply {
        val step = exposureCompensationStep
        if (step > 0) exposureCompensation = (EXPOSURE_EV / step).toInt().coerceIn(minExposureCompensation, maxExposureCompensation)
    }

    private companion object {
        /** Margem do visor: lê quase toda a largura, para o QR não ficar cortado. */
        const val MARGIN = 0.03
        const val EXPOSURE_EV = -1f
    }
}
