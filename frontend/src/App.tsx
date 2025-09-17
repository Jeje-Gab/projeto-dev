import { Routes, Route, Navigate } from "react-router-dom";
import NavBar from "./components/NavBar";
import ProtectedRoute from "./components/ProtectedRoute";

import Login from "./pages/Login";
import Signup from "./pages/Signup";
import DeclarationsList from "./pages/DeclarationsList";
import DeclarationForm from "./pages/DeclarationForm";
import NotFound from "./pages/NotFound";

export default function App() {
    return (
        <>
            <NavBar />
            <div className="container">
                <Routes>
                    <Route path="/" element={<Navigate to="/login" replace />} />
                    <Route path="/login" element={<Login />} />
                    <Route path="/signup" element={<Signup />} />

                    <Route
                        path="/declarations"
                        element={
                            <ProtectedRoute>
                                <DeclarationsList />
                            </ProtectedRoute>
                        }
                    />
                    <Route
                        path="/declarations/new"
                        element={
                            <ProtectedRoute>
                                <DeclarationForm />
                            </ProtectedRoute>
                        }
                    />
                    <Route
                        path="/declarations/:id/edit"
                        element={
                            <ProtectedRoute>
                                <DeclarationForm />
                            </ProtectedRoute>
                        }
                    />

                    <Route path="*" element={<NotFound />} />
                </Routes>
            </div>
        </>
    );
}
