<?php
$rides = require dirname(__DIR__) . '/rides.php';
$pdf = new Dompdf\Dompdf();
$html = '<h1>Tokyo cycling guide</h1>';
foreach ($rides as $ride) {
    $html .= "<h2>{$ride['name']}</h2><p>{$ride['km']} km / {$ride['minutes']} minutes</p>";
}
$pdf->loadHtml($html);
$pdf->setPaper('A5');
$pdf->render();
header('Content-Type: application/pdf');
header('Content-Disposition: inline; filename="rides.pdf"');
echo $pdf->output();
