import { useEffect, useState } from "react";
import styles from "./ChatSideBar.module.css";
import Team from "./Team.jsx";
import Chats from "./Chats.jsx";

// put SideBarButton into separate component

export default function ChatSideBar() {
  const [isTeamShown, setTeamShown] = useState(false);
  const [isChatsShown, setChatsShown] = useState(false);

  return (
    <div className={styles.sideBar}>
      <button
        className={styles.sideBarButton}
        onClick={() => setTeamShown(!isTeamShown)}
      >
        <img src="/teams.png"></img>
      </button>
      {isTeamShown && <Team />}
      <button
        className={styles.sideBarButton}
        onClick={() => setChatsShown(!isChatsShown)}
      >
        <img src="/chats.png"></img>
      </button>
      {isChatsShown && <Chats />}
    </div>
  );
}
