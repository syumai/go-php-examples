<?php

use App\Http\Controllers\WalkController;
use Illuminate\Support\Facades\Route;

Route::get('/', [WalkController::class, 'index']);
Route::get('/api/walks/{slug}', [WalkController::class, 'show']);
Route::post('/api/plan', [WalkController::class, 'plan']);
