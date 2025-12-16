import { useState } from "react";
import { AuthenticatedUsers } from "../mock/MockUsers";
import { Link } from "react-router-dom";
import { useDispatch, useSelector } from "react-redux";
import { setUser } from "../store/slices/authSlice";
import { getCurrentUser, signIn } from "../api/auth";
import { isStatusOK } from "../api/client";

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

async function handleLogin({ email, password }) {
  try {
    const data = await signIn({ email, password });
    return data;
  } catch (e) {
    console.error(e);
    throw e;
  }
}

export default function LogInSection() {
  const [login, setLogin] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [logedIn, setLogedIn] = useState(false);

  const currentUser = useSelector((state) => state.user.currentUser);
  const dispatch = useDispatch();

  const handleLoginChange = (event) => {
    setLogin(event.target.value);
  };

  const handleSubmit = async (event) => {
    event.preventDefault();

    try {
      console.log(login, password);

      const signInResp = await signIn({ email: login, password: password });
      if (isStatusOK(signInResp)) {
        const accessToken = signInResp.token;
        const userResp = await getCurrentUser({
          email: login,
          token: accessToken,
        });
        if (isStatusOK(userResp)) {
          const user = userResp.user;
          console.log("success");
          console.log(user);

          setError("");
          setLogedIn(true);
          dispatch(
            setUser({
              id: user.ID,
              email: user.Email,
              name: user.Name,
              groups: user.Groups,
              isLoggedIn: true,
              avatarUrl: user?.avatarUrl,
            })
          );
        }
      }
    } catch (e) {
      console.error(e);
      setError("Что‑то пошло не так");
    }
  };

  return (
    <>
      {logedIn ? (
        <>
          <p> Welcome, {currentUser.name} </p>
          <Link to="/chat">
            <button style={SUBMIT_BUTTON_STYLES}> GO </button>
          </Link>
        </>
      ) : (
        <form style={{ margin: "50px" }} onSubmit={handleSubmit}>
          <label htmlFor="email">
            email:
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
