import Header from "../components/Header";
import Hero from "../components/Hero";
import MediaContainer from "../components/MediaContainer";
import CTAButton from "../components/CTAButton";

export default function MainPage() {
  return (
    <>
      <Header />
      <section id="home">
        <Hero />
        <MediaContainer />
        <CTAButton />
      </section>
    </>
  );
}
