<?php

use App\Http\Controllers\Admin\UserController;
use App\Http\Controllers\AuthController;
use App\Http\Controllers\DashboardController;
use App\Http\Controllers\Dosen\AssignmentController;
use App\Http\Controllers\Dosen\ComparisonController;
use App\Http\Controllers\Dosen\ExportController;
use App\Http\Controllers\Dosen\RatingController;
use App\Http\Controllers\Mahasiswa\ResponseController;
use Illuminate\Support\Facades\Route;

Route::redirect('/', '/dashboard');

Route::middleware('guest')->group(function () {
    Route::get('/login', [AuthController::class, 'show'])->name('login');
    Route::post('/login', [AuthController::class, 'login'])->middleware('throttle:10,1');
});

Route::middleware('auth')->group(function () {
    Route::post('/logout', [AuthController::class, 'logout'])->name('logout');
    Route::get('/dashboard', DashboardController::class)->name('dashboard');

    // KF-01: pengelolaan akun (admin)
    Route::middleware('role:admin')->prefix('admin')->name('admin.')->group(function () {
        Route::resource('users', UserController::class)->except(['show']);
    });

    // Ekspor (KF-09): admin dan dosen
    Route::middleware('role:admin,dosen')->get('assignments/{assignment}/export', ExportController::class)
        ->name('export');

    // Dosen: KF-02, KF-06, KF-07, KF-08
    Route::middleware('role:dosen')->prefix('dosen')->name('dosen.')->group(function () {
        Route::resource('assignments', AssignmentController::class);
        Route::post('assignments/{assignment}/outputs', [AssignmentController::class, 'storeOutput'])->name('outputs.store');
        Route::delete('outputs/{output}', [AssignmentController::class, 'destroyOutput'])->name('outputs.destroy');
        Route::post('assignments/{assignment}/indicators', [AssignmentController::class, 'storeIndicator'])->name('indicators.store');
        Route::put('indicators/{indicator}', [AssignmentController::class, 'updateIndicator'])->name('indicators.update');
        Route::delete('indicators/{indicator}', [AssignmentController::class, 'destroyIndicator'])->name('indicators.destroy');

        Route::get('assignments/{assignment}/responses', [RatingController::class, 'index'])->name('responses.index');
        Route::get('responses/{response}', [RatingController::class, 'show'])->name('responses.show');
        Route::post('responses/{response}/reanalyze', [RatingController::class, 'reanalyze'])->name('responses.reanalyze');
        Route::get('responses/{response}/rate', [RatingController::class, 'edit'])->name('ratings.edit');
        Route::post('responses/{response}/rate', [RatingController::class, 'store'])->name('ratings.store');
        Route::get('responses/{response}/adjudicate', [RatingController::class, 'adjudicateEdit'])->name('ratings.adjudicate');
        Route::post('responses/{response}/adjudicate', [RatingController::class, 'adjudicateStore'])->name('ratings.adjudicate.store');

        Route::get('assignments/{assignment}/comparison', ComparisonController::class)->name('comparison');
    });

    // Mahasiswa: KF-03, KF-04, KF-07
    Route::middleware('role:mahasiswa')->prefix('mahasiswa')->name('mahasiswa.')->group(function () {
        Route::get('assignments', [ResponseController::class, 'index'])->name('assignments.index');
        Route::get('assignments/{assignment}', [ResponseController::class, 'show'])->name('assignments.show');
        Route::post('assignments/{assignment}/response', [ResponseController::class, 'store'])->name('responses.store');
        Route::get('responses/{response}', [ResponseController::class, 'result'])->name('responses.result');
    });
});
