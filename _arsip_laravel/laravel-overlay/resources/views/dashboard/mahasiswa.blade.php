@extends('layouts.app')
@section('title', 'Dasbor Mahasiswa')
@section('content')
<h1 class="text-xl font-semibold mb-4">Tugas untuk dikerjakan</h1>
@include('mahasiswa.assignments._list', ['assignments' => $assignments, 'submitted' => $submitted])
@endsection
