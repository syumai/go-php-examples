<?php

use App\Http\Controllers\WalkController;
use Illuminate\Support\Facades\Route;

Route::controller(WalkController::class)->group(function () {
    Route::get('/', 'index')->name('walks.index');
    Route::get('/walks/{slug}', 'detail')->name('walks.detail');
    Route::get('/plan', 'planner')->name('plan');
    Route::get('/itinerary', 'itinerary')->name('itinerary');

    Route::get('/api/walks/{slug}', 'show');
    Route::post('/api/plan', 'plan');
});
