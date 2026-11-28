<?php

namespace App\Http\Controllers;

use App\Models\User;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;

class AuthController extends Controller
{
    // Sign-up: one user row. The "hashed" cast of the model hashes the password with the default driver.
    public function register(Request $request): JsonResponse
    {
        $data = $request->validate([
            'email' => ['required', 'string', 'email', 'max:255', 'unique:users,email'],
            'password' => ['required', 'string', 'min:8', 'max:256'],
        ]);

        $user = User::create([
            'name' => $data['email'],
            'email' => $data['email'],
            'password' => $data['password'],
        ]);

        return response()->json(['user' => ['id' => $user->id, 'email' => $user->email]], 201);
    }

    // Sign-in: the session guard of Laravel (Auth::attempt), then a new session id.
    public function login(Request $request): JsonResponse
    {
        $credentials = $request->validate([
            'email' => ['required', 'string', 'email'],
            'password' => ['required', 'string'],
        ]);

        if (! Auth::attempt($credentials)) {
            return response()->json(['message' => 'The email or the password is not correct.'], 401);
        }

        $request->session()->regenerate();
        $user = $request->user();

        return response()->json(['user' => ['id' => $user->id, 'email' => $user->email]]);
    }
}
