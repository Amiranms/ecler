import styles from "./ChatSideBar.module.css";

export default function Team() {
  // mocked yet
  return (
    <div className={styles.teamContainer}>
      <div className={styles.teamMember}>
        <img src="/avatar1.png" />
      </div>
      <div className={styles.teamMember}>
        <img src="/avatar2.png" />
      </div>
      <div className={styles.teamMember}>
        <img src="/avatar3.png" />
      </div>
      <button className={styles.addTeamChatButton}>
        <img src="/plus-add-button.png"></img>
      </button>
    </div>
  );
}
