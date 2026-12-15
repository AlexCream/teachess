// ErrorBoundary.jsx — si una vista falla, muestra el error en vez de dejar la app en blanco.
import { Component } from "react";

class ErrorBoundary extends Component {
  state = { error: null };

  static getDerivedStateFromError(error) {
    return { error };
  }

  componentDidCatch(error, info) {
    console.error(error, info.componentStack);
  }

  render() {
    if (this.state.error) {
      return (
        <div className="alert">
          <p>Algo salió mal en esta pantalla: {String(this.state.error.message || this.state.error)}</p>
          <button onClick={() => this.setState({ error: null })}>Reintentar</button>
        </div>
      );
    }
    return this.props.children;
  }
}

export default ErrorBoundary;
