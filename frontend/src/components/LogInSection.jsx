import { useState } from "react";
import { AuthenticatedUsers } from "../mock/MockUsers";
import { Link } from "react-router-dom";
import { useDispatch, useSelector } from "react-redux";
import { setUser } from "../store/slices/authSlice";

const SUBMIT_BUTTON_STYLES = {
  position: "absolute",
  marginTop: "20px",
  transform: "translateX(-50%)",
  border: "none",
  borderRadius: "8px",
  boxShadow: "0 4px 12px rgba(0,0,0,0.3)",
  cursor: "pointer",
  fontSize: "20px",
  fontFamily: "inherit",
};

export default function LogInSection() {
  const [login, setLogin] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [logedIn, setLogedIn] = useState(false);

  const currentUser = useSelector((state) => state.user.currentUser);
  const dispatch = useDispatch();
  console.log(currentUser);
  const handleLoginChange = (event) => {
    setLogin(event.target.value);
  };

  const handleSubmit = (event) => {
    event.preventDefault();

    const user = AuthenticatedUsers.find(
      (u) => u.login === login && u.password === password
    );

    if (user) {
      console.log("success");
      setError("");
      setLogedIn(true);
      dispatch(
        setUser({
          id: user.id,
          currentUser: user.login,
          isLoggedIn: true,
          imgSrc: user.imgSrc,
        })
      );
      
      console.log(currentUser);
    } else {
      console.log("fail");
      setError("Incorrect login or password");
    }
  };
  return (
    <>
      {logedIn ? (
        <>
          <p> Welcome, {currentUser} </p>
          <Link to="/chat">
            <button style={SUBMIT_BUTTON_STYLES}> GO </button>
          </Link>
        </>
      ) : (
        <form style={{ margin: "50px" }} onSubmit={handleSubmit}>
          <label htmlFor="login">
            login:
            <br />
          </label>
          <input
            style={{
              width: "400px",
            }}
            type="text"
            id="login"
            value={login}
            onChange={handleLoginChange}
          ></input>
          <label htmlFor="password">password: </label>
          <input
            style={{
              width: "400px",
            }}
            type="password"
            id="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          ></input>
          <button type="submit" style={SUBMIT_BUTTON_STYLES}>
            GO
          </button>
          {error && <p style={{ color: "red", margin: "60px" }}>{error}</p>}
        </form>
      )}
    </>
  );
}
